package sso

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/api/internal/core/domain"
	"github.com/qury53/GC_learn/api/internal/core/ports"
)

func (s *Service) Login(ctx context.Context, req domain.LoginRequest, headers ports.HeaderCarrier) (domain.LoginResponse, error) {
	resp, err := s.client.Login(ctx, domain.LoginRequest{Username: req.Username, Password: req.Password}, headers)
	if err != nil {
		return domain.LoginResponse{}, fmt.Errorf("login: %w", err)
	}
	return domain.LoginResponse{AccessToken: resp.AccessToken, UserID: resp.UserID}, nil
}
