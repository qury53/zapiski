package chat

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	core_errors "github.com/qury53/GC_learn/api/internal/core/errors"
	core_cookie "github.com/qury53/GC_learn/api/internal/core/http/cookie"
	core_http_response "github.com/qury53/GC_learn/api/internal/core/http/responce"
	"github.com/qury53/GC_learn/api/internal/core/ports"
)

func pathID(r *http.Request) (int64, error) {
	raw := chi.URLParam(r, "chat_id")
	if raw == "" {
		return 0, fmt.Errorf("missing chat_id: %w", core_errors.ErrInvalidArgument)
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid chat_id: %w", core_errors.ErrInvalidArgument)
	}
	return id, nil
}

func (t *ChatTransport) CreateChat(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	var req ports.CreateChatRequest
	if r.Body != nil && r.ContentLength != 0 {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			responseWriter.ErrorResponse(fmt.Errorf("invalid body: %w", core_errors.ErrInvalidArgument), "invalid create chat request")
			return
		}
	}

	chat, err := t.service.CreateChat(core_cookie.WithForwardedMetadata(r), req)
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to create chat")
		return
	}
	responseWriter.JSONResponse(chat, http.StatusCreated)
}

func (t *ChatTransport) GetChats(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)
	chats, err := t.service.GetChats(core_cookie.WithForwardedMetadata(r))
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to list chats")
		return
	}
	responseWriter.JSONResponse(map[string]any{"chats": chats}, http.StatusOK)
}

func (t *ChatTransport) GetMessages(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)
	chatID, err := pathID(r)
	if err != nil {
		responseWriter.ErrorResponse(err, "invalid chat id")
		return
	}
	messages, err := t.service.GetMessages(core_cookie.WithForwardedMetadata(r), chatID)
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to get messages")
		return
	}
	responseWriter.JSONResponse(map[string]any{"messages": messages}, http.StatusOK)
}

func (t *ChatTransport) ChatCompletion(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)
	chatID, err := pathID(r)
	if err != nil {
		responseWriter.ErrorResponse(err, "invalid chat id")
		return
	}
	var req ports.ChatCompletionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responseWriter.ErrorResponse(fmt.Errorf("invalid body: %w", core_errors.ErrInvalidArgument), "invalid message request")
		return
	}
	response, err := t.service.ChatCompletion(core_cookie.WithForwardedMetadata(r), chatID, req)
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to send message")
		return
	}
	responseWriter.JSONResponse(response, http.StatusOK)
}

func (t *ChatTransport) DeleteChat(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)
	chatID, err := pathID(r)
	if err != nil {
		responseWriter.ErrorResponse(err, "invalid chat id")
		return
	}
	if err := t.service.DeleteChat(core_cookie.WithForwardedMetadata(r), chatID); err != nil {
		responseWriter.ErrorResponse(err, "failed to delete chat")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
