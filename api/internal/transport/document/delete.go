package document

import (
	"net/http"

	core_cookie "github.com/qury53/GC_learn/api/internal/core/http/cookie"
	core_http_response "github.com/qury53/GC_learn/api/internal/core/http/responce"
)

func (t *DocumentTransport) Delete(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	id, err := documentIDFromPath(r)
	if err != nil {
		responseWriter.ErrorResponse(err, "invalid document id")
		return
	}

	ctx := core_cookie.WithForwardedMetadata(r)

	if err := t.service.Delete(ctx, id); err != nil {
		responseWriter.ErrorResponse(err, "failed to delete document")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
