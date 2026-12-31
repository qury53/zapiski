package breaker

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"time"

	"github.com/qury53/GC_learn/platform/logger"
	"github.com/sony/gobreaker/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	maxRequests = 5
	interval    = 30 * time.Second
	timeout     = 15 * time.Second
	minRequests = 5
	failureRate = 0.5
)

// Conn оборачивает gRPC-клиент circuit breaker'ом по каждому методу.
type Conn struct {
	next     grpc.ClientConnInterface
	name     string
	log      *logger.Logger
	mu       sync.Mutex
	breakers map[string]*gobreaker.CircuitBreaker[any]
}

func NewConn(
	conn grpc.ClientConnInterface,
	name string,
	log *logger.Logger,
) *Conn {
	return &Conn{
		next:     conn,
		name:     name,
		log:      log,
		breakers: make(map[string]*gobreaker.CircuitBreaker[any]),
	}
}

func (c *Conn) Invoke(
	ctx context.Context,
	method string,
	args any,
	reply any,
	opts ...grpc.CallOption,
) error {
	_, err := c.breaker(method).Execute(func() (any, error) {
		return nil, c.next.Invoke(ctx, method, args, reply, opts...)
	})
	return err
}

func (c *Conn) NewStream(
	ctx context.Context,
	desc *grpc.StreamDesc,
	method string,
	opts ...grpc.CallOption,
) (grpc.ClientStream, error) {
	cb := c.breaker(method)

	result, err := cb.Execute(func() (any, error) {
		stream, err := c.next.NewStream(ctx, desc, method, opts...)
		if err != nil {
			return nil, err
		}
		return stream, nil
	})
	if err != nil {
		return nil, err
	}

	stream, ok := result.(grpc.ClientStream)
	if !ok || stream == nil {
		return nil, status.Errorf(codes.Internal, "breaker: invalid client stream")
	}

	return &streamWrapper{
		ClientStream: stream,
		cb:           cb,
	}, nil
}

func (c *Conn) breaker(method string) *gobreaker.CircuitBreaker[any] {
	c.mu.Lock()
	defer c.mu.Unlock()

	if cb, ok := c.breakers[method]; ok {
		return cb
	}

	name := c.name + ":" + method
	cb := gobreaker.NewCircuitBreaker[any](gobreaker.Settings{
		Name:        name,
		MaxRequests: maxRequests,
		Interval:    interval,
		Timeout:     timeout,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			if counts.Requests == 0 {
				return false
			}
			failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
			return counts.Requests >= minRequests && failureRatio >= failureRate
		},
		IsSuccessful: isSuccessful,
		OnStateChange: func(name string, from, to gobreaker.State) {
			if c.log == nil {
				return
			}
			c.log.Warn(
				"api client circuit breaker state changed",
				slog.String("name", name),
				slog.String("from", from.String()),
				slog.String("to", to.String()),
			)
		},
	})

	c.breakers[method] = cb
	return cb
}

func isSuccessful(err error) bool {
	if err == nil {
		return true
	}
	if errors.Is(err, context.Canceled) {
		return true
	}

	switch status.Code(err) {
	case codes.Canceled,
		codes.InvalidArgument,
		codes.NotFound,
		codes.AlreadyExists,
		codes.PermissionDenied,
		codes.FailedPrecondition,
		codes.OutOfRange,
		codes.Unauthenticated,
		codes.ResourceExhausted,
		codes.Unimplemented:
		return true
	default:
		return false
	}
}

type streamWrapper struct {
	grpc.ClientStream
	cb   *gobreaker.CircuitBreaker[any]
	once sync.Once
}

func (s *streamWrapper) SendMsg(m any) error {
	err := s.ClientStream.SendMsg(m)
	s.report(err)

	return err
}

func (s *streamWrapper) RecvMsg(m any) error {
	err := s.ClientStream.RecvMsg(m)
	s.report(err)

	return err
}

func (s *streamWrapper) CloseSend() error {
	err := s.ClientStream.CloseSend()
	s.report(err)

	return err
}

func (s *streamWrapper) report(err error) {
	if err == nil || errors.Is(err, io.EOF) {
		return
	}

	s.once.Do(func() {
		_, _ = s.cb.Execute(func() (any, error) {
			return nil, err
		})
	})
}
