package sso

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/api/internal/core/domain"
	"github.com/qury53/GC_learn/api/internal/core/ports"
)

func (s *Service) Refresh(ctx context.Context, refreshToken string, headers ports.HeaderCarrier) (domain.TokenPair, error) {
	resp, err := s.client.Refresh(ctx, refreshToken, headers)
	if err != nil {
		return domain.TokenPair{}, fmt.Errorf("refresh: %w", err)
	}
	return domain.TokenPair{AccessToken: resp.AccessToken, RefreshToken: resp.RefreshToken}, nil
}
