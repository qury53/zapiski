package quiz

import (
	"net/http"

	core_cookie "github.com/qury53/GC_learn/api/internal/core/http/cookie"
	core_http_response "github.com/qury53/GC_learn/api/internal/core/http/responce"
	"github.com/qury53/GC_learn/api/internal/core/ports"
)

type SubmitAttemptResponse struct {
	Attempt   ports.Attempt          `json:"attempt"`
	Questions []ports.GradedQuestion `json:"questions"`
}

func (t *QuizTransport) SubmitAttempt(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	attemptID, err := pathID(r, "attempt_id")
	if err != nil {
		responseWriter.ErrorResponse(err, "invalid attempt id")
		return
	}

	ctx := core_cookie.WithForwardedMetadata(r)

	attempt, questions, err := t.service.SubmitAttempt(ctx, attemptID)
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to submit attempt")
		return
	}

	responseWriter.JSONResponse(SubmitAttemptResponse{
		Attempt:   attempt,
		Questions: questions,
	}, http.StatusOK)
}
