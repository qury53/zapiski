package sso

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/api/internal/core/domain"
	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/tracing"
)

func (s *Service) Login(ctx context.Context, req domain.LoginRequest, headers ports.HeaderCarrier) (resp domain.LoginResponse, err error) {
	ctx, span := tracing.StartSpan(ctx, "sso.login")
	defer func() { tracing.EndSpan(span, err) }()

	out, err := s.client.Login(ctx, domain.LoginRequest{Username: req.Username, Password: req.Password}, headers)
	if err != nil {
		return domain.LoginResponse{}, fmt.Errorf("login: %w", err)
	}
	return domain.LoginResponse{AccessToken: out.AccessToken, UserID: out.UserID}, nil
}
