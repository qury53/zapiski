package sso

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/api/internal/core/domain"
)

func (s *Service) Register(ctx context.Context, req domain.RegisterRequest) (domain.RegisterResponse, error) {
	resp, err := s.client.Register(ctx, domain.RegisterRequest{
		Username: req.Username,
		Password: req.Password,
		Email:    req.Email,
	})
	if err != nil {
		return domain.RegisterResponse{}, fmt.Errorf("register: %w", err)
	}

	return domain.RegisterResponse{UserID: resp.UserID, Status: resp.Status}, nil
}
