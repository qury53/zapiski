package sso

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/tracing"
)

func (s *Service) Logout(ctx context.Context, refreshToken string, headers ports.HeaderCarrier) (err error) {
	ctx, span := tracing.StartSpan(ctx, "sso.logout")
	defer func() { tracing.EndSpan(span, err) }()

	if err = s.client.Logout(ctx, refreshToken, headers); err != nil {
		return fmt.Errorf("logout: %w", err)
	}
	return nil
}
