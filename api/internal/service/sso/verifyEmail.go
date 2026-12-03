package sso

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/api/internal/core/domain"
	"github.com/qury53/GC_learn/api/internal/core/ports"
)

func (s *Service) VerifyEmail(ctx context.Context, req domain.VerifyEmailRequest, headers ports.HeaderCarrier) (domain.VerifyEmailResponse, error) {
	resp, err := s.client.VerifyEmail(ctx, domain.VerifyEmailRequest{Email: req.Email, Code: req.Code}, headers)
	if err != nil {
		return domain.VerifyEmailResponse{}, fmt.Errorf("verify email: %w", err)
	}
	return domain.VerifyEmailResponse{Status: domain.AuthStatus(resp.Status)}, nil
}
