package user

import (
	"encoding/json"
	"fmt"
	"net/http"

	core_errors "github.com/qury53/GC_learn/api/internal/core/errors"
	core_cookie "github.com/qury53/GC_learn/api/internal/core/http/cookie"
	core_http_response "github.com/qury53/GC_learn/api/internal/core/http/responce"
	"github.com/qury53/GC_learn/api/internal/core/ports"
)

func (t *UserTransport) GetProfile(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	profile, err := t.service.GetProfile(core_cookie.WithForwardedMetadata(r))
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to get profile")
		return
	}

	responseWriter.JSONResponse(profile, http.StatusOK)
}

func (t *UserTransport) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	var req ports.UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responseWriter.ErrorResponse(
			fmt.Errorf("invalid body: %w", core_errors.ErrInvalidArgument),
			"invalid update profile request",
		)
		return
	}

	profile, err := t.service.UpdateProfile(core_cookie.WithForwardedMetadata(r), req)
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to update profile")
		return
	}

	responseWriter.JSONResponse(profile, http.StatusOK)
}
