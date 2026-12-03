package sso

import "github.com/qury53/GC_learn/api/internal/core/domain"

func toDomainRegisterRequest(req RegisterRequest) domain.RegisterRequest {
	return domain.RegisterRequest{Username: req.Username, Password: req.Password, Email: req.Email}
}

func fromDomainRegisterResponse(resp domain.RegisterResponse) RegisterResponse {
	return RegisterResponse{UserID: resp.UserID, Status: string(resp.Status)}
}

func toDomainLoginRequest(req LoginRequest) domain.LoginRequest {
	return domain.LoginRequest{Username: req.Username, Password: req.Password}
}

func fromDomainLoginResponse(resp domain.LoginResponse) LoginResponse {
	return LoginResponse{AccessToken: resp.AccessToken, UserID: resp.UserID}
}

func fromDomainTokenPair(resp domain.TokenPair) TokenPair {
	return TokenPair{AccessToken: resp.AccessToken, RefreshToken: resp.RefreshToken}
}

func toDomainVerifyEmailRequest(req VerifyEmailRequest) domain.VerifyEmailRequest {
	return domain.VerifyEmailRequest{Email: req.Email, Code: req.Code}
}

func fromDomainVerifyEmailResponse(resp domain.VerifyEmailResponse) VerifyEmailResponse {
	return VerifyEmailResponse{Status: AuthStatus(resp.Status)}
}

func toDomainOauthConnectRequest(req OauthConnectRequest) domain.OauthConnectRequest {
	return domain.OauthConnectRequest{
		Provider:            req.Provider,
		RedirectURI:         req.RedirectURI,
		CodeChallenge:       req.CodeChallenge,
		CodeChallengeMethod: req.CodeChallengeMethod,
	}
}

func fromDomainOauthConnectResponse(resp domain.OauthConnectResponse) OauthConnectResponse {
	return OauthConnectResponse{AuthorizationURL: resp.AuthorizationURL, OAuthState: resp.OAuthState}
}

func toDomainOauthCallbackRequest(req OauthCallbackRequest) domain.OauthCallbackRequest {
	return domain.OauthCallbackRequest{Provider: req.Provider, Code: req.Code, State: req.State, CodeVerifier: req.CodeVerifier}
}

func fromDomainOauthCallbackResponse(resp domain.OauthCallbackResponse) OauthCallbackResponse {
	return OauthCallbackResponse{AccessToken: resp.AccessToken, UserID: resp.UserID}
}
