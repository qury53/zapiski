package quiz

import (
	"fmt"
	"net/http"

	core_errors "github.com/qury53/GC_learn/api/internal/core/errors"
	core_cookie "github.com/qury53/GC_learn/api/internal/core/http/cookie"
	core_http_response "github.com/qury53/GC_learn/api/internal/core/http/responce"
	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/auth"
)

type ListUserAttemptsResponse struct {
	Attempts []ports.Attempt `json:"attempts"`
}

func (t *QuizTransport) ListUserAttempts(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	userID, ok := auth.UserIDFrom(r.Context())
	if !ok {
		responseWriter.ErrorResponse(
			fmt.Errorf("missing user identity: %w", core_errors.ErrUnauthorized),
			"unauthorized",
		)
		return
	}

	limit, err := queryInt32(r, "limit")
	if err != nil {
		responseWriter.ErrorResponse(err, "invalid limit")
		return
	}

	offset, err := queryInt32(r, "offset")
	if err != nil {
		responseWriter.ErrorResponse(err, "invalid offset")
		return
	}

	ctx := core_cookie.WithForwardedMetadata(r)

	attempts, err := t.service.ListUserAttempts(ctx, userID, limit, offset)
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to list user attempts")
		return
	}

	responseWriter.JSONResponse(ListUserAttemptsResponse{Attempts: attempts}, http.StatusOK)
}
