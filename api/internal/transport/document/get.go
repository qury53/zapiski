package document

import (
	"net/http"

	core_cookie "github.com/qury53/GC_learn/api/internal/core/http/cookie"
	core_http_response "github.com/qury53/GC_learn/api/internal/core/http/responce"
)

func (t *DocumentTransport) Get(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	id, err := documentIDFromPath(r)
	if err != nil {
		responseWriter.ErrorResponse(err, "invalid document id")
		return
	}

	ctx := core_cookie.WithForwardedMetadata(r)

	document, err := t.service.Get(ctx, id)
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to get document")
		return
	}

	responseWriter.JSONResponse(document, http.StatusOK)
}
