package sso

import (
	"encoding/json"
	"fmt"
	"net/http"

	core_errors "github.com/qury53/GC_learn/api/internal/core/errors"
	core_cookie "github.com/qury53/GC_learn/api/internal/core/http/cookie"
	metadata_carrier "github.com/qury53/GC_learn/api/internal/core/http/metadata"
	core_http_response "github.com/qury53/GC_learn/api/internal/core/http/responce"
	"google.golang.org/grpc/metadata"
)

type OauthConnectRequest struct {
	Provider            string `json:"provider"`
	RedirectURI         string `json:"redirect_uri"`
	CodeChallenge       string `json:"code_challenge"`
	CodeChallengeMethod string `json:"code_challenge_method"`
	CodeVerifier        string `json:"code_verifier"`
}

type OauthConnectResponse struct {
	AuthorizationURL string `json:"authorization_url"`
	OAuthState       string `json:"oauth_state"`
}

func (h *AuthHandler) GetOAuthConnectUrl(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := h.log
	rw := core_http_response.NewHTTPResponseHandler(log, w)

	var req OauthConnectRequest
	if r.Method == http.MethodGet {
		query := r.URL.Query()
		req = OauthConnectRequest{
			Provider:            query.Get("provider"),
			RedirectURI:         query.Get("redirect_uri"),
			CodeChallenge:       query.Get("code_challenge"),
			CodeChallengeMethod: query.Get("code_challenge_method"),
			CodeVerifier:        query.Get("code_verifier"),
		}
	} else if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		rw.ErrorResponse(err, "invalid body")
		return
	}

	if req.Provider == "" || req.RedirectURI == "" || req.CodeChallenge == "" {
		rw.ErrorResponse(fmt.Errorf("%w: missing required fields", core_errors.ErrInvalidArgument), "missing required fields")
		return
	}
	if req.CodeVerifier == "" {
		rw.ErrorResponse(fmt.Errorf("%w: missing code_verifier", core_errors.ErrInvalidArgument), "missing code_verifier")
		return
	}
	if len(req.CodeVerifier) < 43 || len(req.CodeVerifier) > 128 {
		rw.ErrorResponse(fmt.Errorf("%w: invalid code_verifier length", core_errors.ErrInvalidArgument), "invalid code_verifier length")
		return
	}
	if req.CodeChallengeMethod == "" {
		req.CodeChallengeMethod = "S256"
	}

	ctx = core_cookie.WithForwardedMetadata(r)
	headerMD := metadata.MD{}
	headers := metadata_carrier.NewGRPCCarrier(&headerMD)

	resp, err := h.service.GetOAuthConnectUrl(ctx, toDomainOauthConnectRequest(req), headers)
	if err != nil {
		rw.ErrorResponse(err, "failed to get oauth connect url")
		return
	}

	writeOAuthVerifierCookie(w, r, req.CodeVerifier)
	core_cookie.WriteSetCookiesFromMetadata(w, headerMD)
	rw.JSONResponse(fromDomainOauthConnectResponse(resp), http.StatusOK)
}
