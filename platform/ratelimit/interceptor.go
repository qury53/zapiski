package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis_rate/v10"
	"github.com/qury53/GC_learn/platform/auth"
	clientip "github.com/qury53/GC_learn/platform/client_ip"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type KeyFunc func(ctx context.Context, req any) (string, error)

type Policy struct {
	Limit redis_rate.Limit
	Key   KeyFunc
}

var (
	LoginIP   = redis_rate.PerMinute(5)
	LoginUser = redis_rate.PerHour(10)
	APIUser   = redis_rate.PerMinute(200)
	AIRequest = redis_rate.PerMinute(40)
	AITokens  = redis_rate.Limit{Rate: 100_000, Period: 24 * time.Hour, Burst: 100_000}
)

func StreamServerInterceptor(l *Limiter, policies map[string]Policy) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		p, ok := policies[info.FullMethod]
		if !ok {
			return handler(srv, ss)
		}

		if p.Limit.IsZero() {
			return status.Error(codes.Internal, "rate limit policy is not configured")
		}

		ctx := ss.Context()
		key, err := p.Key(ctx, nil)
		if err != nil {
			return status.Error(codes.Unauthenticated, err.Error())
		}

		result, err := l.Allow(
			ctx,
			info.FullMethod+":"+key,
			p.Limit,
		)
		if err != nil {
			return status.Error(codes.Internal, "rate limiter unavailable")
		}

		if result.Allowed == 0 {
			return status.Errorf(
				codes.ResourceExhausted,
				"retry after %s",
				result.RetryAfter,
			)
		}

		return handler(srv, ss)
	}
}

func UnaryServerInterceptor(l *Limiter, policies map[string]Policy) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		p, ok := policies[info.FullMethod]
		if !ok {
			return handler(ctx, req)
		}
		if p.Limit.IsZero() {
			return nil, status.Error(codes.Internal, "rate limit policy is not configured")
		}

		key, err := p.Key(ctx, req)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, err.Error())
		}

		res, err := l.Allow(ctx, info.FullMethod+":"+key, p.Limit)
		if err != nil {
			return nil, status.Error(codes.Internal, "rate limiter unavailable")
		}
		if res.Allowed == 0 {
			return nil, status.Errorf(codes.ResourceExhausted, "retry after %s", res.RetryAfter)
		}

		return handler(ctx, req)
	}
}

func IPKey(ctx context.Context, _ any) (string, error) {
	addr, ok := clientip.From(ctx)
	if !ok {
		return "", fmt.Errorf("no client ip")
	}

	return fmt.Sprintf("ip:%s", addr.String()), nil
}

func UserIDKey(ctx context.Context, _ any) (string, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return "", fmt.Errorf("no identity")
	}

	return fmt.Sprintf("%d", userID), nil
}
