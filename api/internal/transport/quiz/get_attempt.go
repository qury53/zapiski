package quiz

import (
	"net/http"

	core_cookie "github.com/qury53/GC_learn/api/internal/core/http/cookie"
	core_http_response "github.com/qury53/GC_learn/api/internal/core/http/responce"
	"github.com/qury53/GC_learn/api/internal/core/ports"
)

type GetAttemptResponse struct {
	Attempt   ports.Attempt          `json:"attempt"`
	Answers   []ports.UserAnswer     `json:"answers"`
	Questions []ports.GradedQuestion `json:"questions"`
}

func (t *QuizTransport) GetAttempt(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	attemptID, err := pathID(r, "attempt_id")
	if err != nil {
		responseWriter.ErrorResponse(err, "invalid attempt id")
		return
	}

	ctx := core_cookie.WithForwardedMetadata(r)

	attempt, answers, questions, err := t.service.GetAttempt(ctx, attemptID)
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to get attempt")
		return
	}

	responseWriter.JSONResponse(GetAttemptResponse{
		Attempt:   attempt,
		Answers:   answers,
		Questions: questions,
	}, http.StatusOK)
}
