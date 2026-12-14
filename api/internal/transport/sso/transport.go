package sso

import (
	"context"
	"net/http"
	"strings"

	"github.com/qury53/GC_learn/api/internal/core/domain"
	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/logger"
	"google.golang.org/grpc/metadata"
)

type AuthService interface {
	Register(ctx context.Context, req domain.RegisterRequest) (domain.RegisterResponse, error)
	Login(ctx context.Context, req domain.LoginRequest, headers ports.HeaderCarrier) (domain.LoginResponse, error)
	Refresh(ctx context.Context, refreshToken string, headers ports.HeaderCarrier) (domain.TokenPair, error)
	Logout(ctx context.Context, refreshToken string, headers ports.HeaderCarrier) error
	VerifyEmail(ctx context.Context, req domain.VerifyEmailRequest, headers ports.HeaderCarrier) (domain.VerifyEmailResponse, error)
	HandleOAuthCallback(ctx context.Context, req domain.OauthCallbackRequest, headers ports.HeaderCarrier) (domain.OauthCallbackResponse, error)
	GetOAuthConnectUrl(ctx context.Context, req domain.OauthConnectRequest, headers ports.HeaderCarrier) (domain.OauthConnectResponse, error)
}

type AuthHandler struct {
	service AuthService
	log     *logger.Logger
}

func NewAuthHandler(service AuthService, log *logger.Logger) *AuthHandler {
	return &AuthHandler{service: service, log: log}
}

func extractRefreshFromCookie(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}

	var rawCookies []string
	rawCookies = append(rawCookies, md.Get("cookie")...)

	if len(rawCookies) == 0 {
		return ""
	}

	req := &http.Request{Header: http.Header{}}
	for _, line := range rawCookies {
		req.Header.Add("Cookie", strings.TrimSpace(line))
	}

	if cookie, err := req.Cookie("refresh_token"); err == nil {
		return cookie.Value
	}
	return ""
}

func extractCodeVerifierFromCookie(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}

	var rawCookies []string
	rawCookies = append(rawCookies, md.Get("cookie")...)

	if len(rawCookies) == 0 {
		return ""
	}

	req := &http.Request{Header: http.Header{}}
	for _, line := range rawCookies {
		req.Header.Add("Cookie", strings.TrimSpace(line))
	}

	if cookie, err := req.Cookie("code_verifier"); err == nil {
		return cookie.Value
	}
	return ""
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}
