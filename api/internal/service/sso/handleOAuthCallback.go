package sso

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/api/internal/core/domain"
	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/tracing"
)

func (s *Service) HandleOAuthCallback(ctx context.Context, req domain.OauthCallbackRequest, headers ports.HeaderCarrier) (resp domain.OauthCallbackResponse, err error) {
	ctx, span := tracing.StartSpan(ctx, "sso.handle_oauth_callback")
	defer func() { tracing.EndSpan(span, err) }()

	out, err := s.client.HandleOAuthCallback(ctx, domain.OauthCallbackRequest{
		Provider:     req.Provider,
		Code:         req.Code,
		State:        req.State,
		CodeVerifier: req.CodeVerifier,
	}, headers)
	if err != nil {
		return domain.OauthCallbackResponse{}, fmt.Errorf("handle oauth callback: %w", err)
	}
	return domain.OauthCallbackResponse{AccessToken: out.AccessToken, UserID: out.UserID}, nil
}
