package notes

import (
	"net/http"

	core_cookie "github.com/qury53/GC_learn/api/internal/core/http/cookie"
	core_http_response "github.com/qury53/GC_learn/api/internal/core/http/responce"
	"github.com/qury53/GC_learn/api/internal/core/ports"
)

func (t *NoteTransport) CreateNote(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	var req ports.CreateNoteRequest
	if err := decodeBody(r, &req); err != nil {
		responseWriter.ErrorResponse(err, "invalid create note request")
		return
	}

	note, err := t.service.CreateNote(core_cookie.WithForwardedMetadata(r), req)
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to create note")
		return
	}

	responseWriter.JSONResponse(note, http.StatusCreated)
}

func (t *NoteTransport) SaveNoteFromMessage(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	var req ports.SaveNoteFromMessageRequest
	if err := decodeBody(r, &req); err != nil {
		responseWriter.ErrorResponse(err, "invalid save note request")
		return
	}

	note, err := t.service.SaveNoteFromMessage(core_cookie.WithForwardedMetadata(r), req)
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to save note from message")
		return
	}

	responseWriter.JSONResponse(note, http.StatusCreated)
}

func (t *NoteTransport) GetNote(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	id, err := pathID(r, "note_id")
	if err != nil {
		responseWriter.ErrorResponse(err, "invalid note id")
		return
	}

	note, err := t.service.GetNote(core_cookie.WithForwardedMetadata(r), id)
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to get note")
		return
	}

	responseWriter.JSONResponse(note, http.StatusOK)
}

func (t *NoteTransport) ListNotes(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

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
	chatID, err := queryInt64(r, "chat_id")
	if err != nil {
		responseWriter.ErrorResponse(err, "invalid chat_id")
		return
	}

	req := ports.ListNotesRequest{
		Limit:  limit,
		Offset: offset,
		Source: ports.NoteSource(r.URL.Query().Get("source")),
		ChatID: chatID,
	}

	response, err := t.service.ListNotes(core_cookie.WithForwardedMetadata(r), req)
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to list notes")
		return
	}

	responseWriter.JSONResponse(response, http.StatusOK)
}

func (t *NoteTransport) UpdateNote(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	id, err := pathID(r, "note_id")
	if err != nil {
		responseWriter.ErrorResponse(err, "invalid note id")
		return
	}

	var req ports.UpdateNoteRequest
	if err := decodeBody(r, &req); err != nil {
		responseWriter.ErrorResponse(err, "invalid update note request")
		return
	}

	note, err := t.service.UpdateNote(core_cookie.WithForwardedMetadata(r), id, req)
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to update note")
		return
	}

	responseWriter.JSONResponse(note, http.StatusOK)
}

func (t *NoteTransport) DeleteNote(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	id, err := pathID(r, "note_id")
	if err != nil {
		responseWriter.ErrorResponse(err, "invalid note id")
		return
	}
	version, err := queryInt64(r, "version")
	if err != nil {
		responseWriter.ErrorResponse(err, "invalid version")
		return
	}

	if err := t.service.DeleteNote(core_cookie.WithForwardedMetadata(r), id, version); err != nil {
		responseWriter.ErrorResponse(err, "failed to delete note")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
