package sso

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/api/internal/core/domain"
	"github.com/qury53/GC_learn/platform/tracing"
)

func (s *Service) Register(ctx context.Context, req domain.RegisterRequest) (resp domain.RegisterResponse, err error) {
	ctx, span := tracing.StartSpan(ctx, "sso.register")
	defer func() { tracing.EndSpan(span, err) }()

	out, err := s.client.Register(ctx, domain.RegisterRequest{
		Username: req.Username,
		Password: req.Password,
		Email:    req.Email,
	})
	if err != nil {
		return domain.RegisterResponse{}, fmt.Errorf("register: %w", err)
	}

	return domain.RegisterResponse{UserID: out.UserID, Status: out.Status}, nil
}
