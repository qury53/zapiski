package quiz

import (
	"net/http"

	core_cookie "github.com/qury53/GC_learn/api/internal/core/http/cookie"
	core_http_response "github.com/qury53/GC_learn/api/internal/core/http/responce"
	"github.com/qury53/GC_learn/api/internal/core/ports"
)

func (t *QuizTransport) GenerateQuiz(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	var req ports.GenerateQuizRequest
	if err := decodeBody(r, &req); err != nil {
		responseWriter.ErrorResponse(err, "invalid quiz generation request")
		return
	}

	ctx := core_cookie.WithForwardedMetadata(r)

	quiz, err := t.service.GenerateQuiz(ctx, req)
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to generate quiz")
		return
	}

	responseWriter.JSONResponse(quiz, http.StatusCreated)
}
