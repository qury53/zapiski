package ports

import (
	"context"

	"github.com/qury53/GC_learn/api/internal/core/domain"
)

type HeaderCarrier interface {
	Add(key, value string)
	Values(key string) []string
}

type SSOClient interface {
	Register(ctx context.Context, req domain.RegisterRequest) (domain.RegisterResponse, error)
	Login(ctx context.Context, req domain.LoginRequest, headers HeaderCarrier) (domain.LoginResponse, error)
	Refresh(ctx context.Context, refreshToken string, headers HeaderCarrier) (domain.TokenPair, error)
	Logout(ctx context.Context, refreshToken string, headers HeaderCarrier) error
	VerifyEmail(ctx context.Context, req domain.VerifyEmailRequest, headers HeaderCarrier) (domain.VerifyEmailResponse, error)
	HandleOAuthCallback(ctx context.Context, req domain.OauthCallbackRequest, headers HeaderCarrier) (domain.OauthCallbackResponse, error)
	GetOAuthConnectUrl(ctx context.Context, req domain.OauthConnectRequest, headers HeaderCarrier) (domain.OauthConnectResponse, error)
}
