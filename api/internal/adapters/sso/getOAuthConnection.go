package adapters_sso

import (
	"context"
	ssov1 "shared/pkg/proto/sso/v1"

	"github.com/qury53/GC_learn/api/internal/core/domain"

	"github.com/qury53/GC_learn/api/internal/core/ports"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func (c *GRPCClient) GetOAuthConnectUrl(ctx context.Context, req domain.OauthConnectRequest, headers ports.HeaderCarrier) (domain.OauthConnectResponse, error) {
	provider, err := oauthProviderToPB(req.Provider)
	if err != nil {
		return domain.OauthConnectResponse{}, err
	}
	method, err := codeChallengeMethodToPB(req.CodeChallengeMethod)
	if err != nil {
		return domain.OauthConnectResponse{}, err
	}
	var headerMD, trailerMD metadata.MD
	resp, err := c.client.GetOAuthConnectUrl(ctx, &ssov1.OAuthConnectRequest{
		Provider:            provider,
		RedirectUri:         req.RedirectURI,
		CodeChallenge:       req.CodeChallenge,
		CodeChallengeMethod: method,
	}, grpc.Header(&headerMD), grpc.Trailer(&trailerMD))
	copySetCookies(headers, headerMD, trailerMD)
	if err != nil {
		return domain.OauthConnectResponse{}, err
	}
	return domain.OauthConnectResponse{AuthorizationURL: resp.GetAuthorizationUrl(), OAuthState: resp.GetOauthState()}, nil
}
