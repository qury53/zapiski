package sso

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/api/internal/core/domain"
	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/tracing"
)

func (s *Service) Refresh(ctx context.Context, refreshToken string, headers ports.HeaderCarrier) (resp domain.TokenPair, err error) {
	ctx, span := tracing.StartSpan(ctx, "sso.refresh")
	defer func() { tracing.EndSpan(span, err) }()

	out, err := s.client.Refresh(ctx, refreshToken, headers)
	if err != nil {
		return domain.TokenPair{}, fmt.Errorf("refresh: %w", err)
	}
	return domain.TokenPair{AccessToken: out.AccessToken, RefreshToken: out.RefreshToken}, nil
}
