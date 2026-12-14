package clientip

import (
	"context"
	"net/netip"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
)

type wrappedServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedServerStream) Context() context.Context {
	return w.ctx
}

type ctxKey struct{}

func From(ctx context.Context) (netip.Addr, bool) {
	addr, ok := ctx.Value(ctxKey{}).(netip.Addr)
	return addr, ok
}

func StreamServerInterceptor() grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		ctx := ss.Context()
		if addr, ok := resolve(ctx); ok {
			ctx = context.WithValue(ctx, ctxKey{}, addr)
		}

		return handler(srv, &wrappedServerStream{ServerStream: ss, ctx: ctx})
	}
}

func UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if addr, ok := resolve(ctx); ok {
			ctx = context.WithValue(ctx, ctxKey{}, addr)
		}
		return handler(ctx, req)
	}
}

func resolve(ctx context.Context) (netip.Addr, bool) {
	// 1. то, что положил api
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if v := md.Get("x-client-ip"); len(v) > 0 {
			if addr, err := netip.ParseAddr(strings.TrimSpace(v[0])); err == nil {
				return addr.Unmap(), true
			}
		}
	}

	// 2. fallback: прямой вызов или тесты
	if p, ok := peer.FromContext(ctx); ok && p.Addr != nil {
		if ap, err := netip.ParseAddrPort(p.Addr.String()); err == nil {
			return ap.Addr().Unmap(), true
		}
	}

	return netip.Addr{}, false
}
