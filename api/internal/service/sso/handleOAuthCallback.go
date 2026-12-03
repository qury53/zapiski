package sso

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/api/internal/core/domain"
	"github.com/qury53/GC_learn/api/internal/core/ports"
)

func (s *Service) HandleOAuthCallback(ctx context.Context, req domain.OauthCallbackRequest, headers ports.HeaderCarrier) (domain.OauthCallbackResponse, error) {
	resp, err := s.client.HandleOAuthCallback(ctx, domain.OauthCallbackRequest{
		Provider:     req.Provider,
		Code:         req.Code,
		State:        req.State,
		CodeVerifier: req.CodeVerifier,
	}, headers)
	if err != nil {
		return domain.OauthCallbackResponse{}, fmt.Errorf("handle oauth callback: %w", err)
	}
	return domain.OauthCallbackResponse{AccessToken: resp.AccessToken, UserID: resp.UserID}, nil
}
