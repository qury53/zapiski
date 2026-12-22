package sso

import (
	"net/http"
	"strings"
	"time"
)

const (
	oauthCodeVerifierCookie = "code_verifier"
	oauthCallbackPath       = "/api/v1/auth/oauth/callback"
	oauthCodeVerifierTTL    = 10 * time.Minute
)

func writeOAuthVerifierCookie(w http.ResponseWriter, r *http.Request, verifier string) {
	http.SetCookie(w, &http.Cookie{
		Name:     oauthCodeVerifierCookie,
		Value:    verifier,
		Path:     oauthCallbackPath,
		MaxAge:   int(oauthCodeVerifierTTL / time.Second),
		HttpOnly: true,
		Secure:   isSecureRequest(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func clearOAuthVerifierCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     oauthCodeVerifierCookie,
		Value:    "",
		Path:     oauthCallbackPath,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   isSecureRequest(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func isSecureRequest(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	proto := r.Header.Get("X-Forwarded-Proto")
	if idx := strings.IndexByte(proto, ','); idx >= 0 {
		proto = proto[:idx]
	}
	return strings.EqualFold(strings.TrimSpace(proto), "https")
}
