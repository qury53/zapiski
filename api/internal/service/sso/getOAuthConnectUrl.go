package sso

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/api/internal/core/domain"
	"github.com/qury53/GC_learn/api/internal/core/ports"
)

func (s *Service) GetOAuthConnectUrl(ctx context.Context, req domain.OauthConnectRequest, headers ports.HeaderCarrier) (domain.OauthConnectResponse, error) {
	resp, err := s.client.GetOAuthConnectUrl(ctx, domain.OauthConnectRequest{
		Provider:            req.Provider,
		RedirectURI:         req.RedirectURI,
		CodeChallenge:       req.CodeChallenge,
		CodeChallengeMethod: req.CodeChallengeMethod,
	}, headers)
	if err != nil {
		return domain.OauthConnectResponse{}, fmt.Errorf("get oauth connect url: %w", err)
	}
	return domain.OauthConnectResponse{AuthorizationURL: resp.AuthorizationURL, OAuthState: resp.OAuthState}, nil
}
