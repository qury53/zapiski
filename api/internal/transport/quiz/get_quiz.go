package quiz

import (
	"net/http"

	core_cookie "github.com/qury53/GC_learn/api/internal/core/http/cookie"
	core_http_response "github.com/qury53/GC_learn/api/internal/core/http/responce"
)

func (t *QuizTransport) GetQuiz(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	quizID, err := pathID(r, "quiz_id")
	if err != nil {
		responseWriter.ErrorResponse(err, "invalid quiz id")
		return
	}

	ctx := core_cookie.WithForwardedMetadata(r)

	quiz, err := t.service.GetQuiz(ctx, quizID)
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to get quiz")
		return
	}

	responseWriter.JSONResponse(quiz, http.StatusOK)
}
