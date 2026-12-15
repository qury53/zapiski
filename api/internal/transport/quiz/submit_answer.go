package quiz

import (
	"net/http"

	core_cookie "github.com/qury53/GC_learn/api/internal/core/http/cookie"
	core_http_response "github.com/qury53/GC_learn/api/internal/core/http/responce"
)

type SubmitAnswerRequest struct {
	QuestionID        int64   `json:"question_id"`
	SelectedOptionIDs []int64 `json:"selected_option_ids"`
	TextAnswer        string  `json:"text_answer"`
}

func (t *QuizTransport) SubmitAnswer(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	attemptID, err := pathID(r, "attempt_id")
	if err != nil {
		responseWriter.ErrorResponse(err, "invalid attempt id")
		return
	}

	var req SubmitAnswerRequest
	if err := decodeBody(r, &req); err != nil {
		responseWriter.ErrorResponse(err, "invalid answer body")
		return
	}

	ctx := core_cookie.WithForwardedMetadata(r)

	if err := t.service.SubmitAnswer(
		ctx,
		attemptID,
		req.QuestionID,
		req.SelectedOptionIDs,
		req.TextAnswer,
	); err != nil {
		responseWriter.ErrorResponse(err, "failed to submit answer")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
