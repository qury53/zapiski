package goal

import (
	"net/http"

	core_cookie "github.com/qury53/GC_learn/api/internal/core/http/cookie"
	core_http_response "github.com/qury53/GC_learn/api/internal/core/http/responce"
	"github.com/qury53/GC_learn/api/internal/core/ports"
)

func (t *GoalTransport) CreateGoal(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	var req ports.CreateGoalRequest
	if err := decodeBody(r, &req); err != nil {
		responseWriter.ErrorResponse(err, "invalid create goal request")
		return
	}

	goal, err := t.service.CreateGoal(core_cookie.WithForwardedMetadata(r), req)
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to create goal")
		return
	}

	responseWriter.JSONResponse(goal, http.StatusCreated)
}

func (t *GoalTransport) ListGoals(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	response, err := t.service.ListGoals(core_cookie.WithForwardedMetadata(r))
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to list goals")
		return
	}

	responseWriter.JSONResponse(response, http.StatusOK)
}

func (t *GoalTransport) GetGoal(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	id, err := pathID(r, "goal_id")
	if err != nil {
		responseWriter.ErrorResponse(err, "invalid goal id")
		return
	}

	goal, err := t.service.GetGoal(core_cookie.WithForwardedMetadata(r), id)
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to get goal")
		return
	}

	responseWriter.JSONResponse(goal, http.StatusOK)
}

func (t *GoalTransport) UpdateGoal(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	id, err := pathID(r, "goal_id")
	if err != nil {
		responseWriter.ErrorResponse(err, "invalid goal id")
		return
	}

	var req ports.UpdateGoalRequest
	if err := decodeBody(r, &req); err != nil {
		responseWriter.ErrorResponse(err, "invalid update goal request")
		return
	}

	goal, err := t.service.UpdateGoal(core_cookie.WithForwardedMetadata(r), id, req)
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to update goal")
		return
	}

	responseWriter.JSONResponse(goal, http.StatusOK)
}

func (t *GoalTransport) DeleteGoal(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	id, err := pathID(r, "goal_id")
	if err != nil {
		responseWriter.ErrorResponse(err, "invalid goal id")
		return
	}

	if err := t.service.DeleteGoal(core_cookie.WithForwardedMetadata(r), id); err != nil {
		responseWriter.ErrorResponse(err, "failed to delete goal")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (t *GoalTransport) GetTelegramChatID(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	chatID, err := t.service.GetTelegramChatID(core_cookie.WithForwardedMetadata(r))
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to get telegram chat id")
		return
	}

	responseWriter.JSONResponse(ports.TelegramChat{TelegramChatID: chatID}, http.StatusOK)
}

func (t *GoalTransport) SetTelegramChatID(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	var req ports.SetTelegramChatRequest
	if err := decodeBody(r, &req); err != nil {
		responseWriter.ErrorResponse(err, "invalid telegram chat request")
		return
	}

	chatID, err := t.service.SetTelegramChatID(core_cookie.WithForwardedMetadata(r), req)
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to set telegram chat id")
		return
	}

	responseWriter.JSONResponse(ports.TelegramChat{TelegramChatID: chatID}, http.StatusOK)
}

func (t *GoalTransport) RequestTelegramVerification(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	var req ports.TelegramVerificationRequest
	if err := decodeBody(r, &req); err != nil {
		responseWriter.ErrorResponse(err, "invalid telegram verification request")
		return
	}

	verification, err := t.service.RequestTelegramVerification(
		core_cookie.WithForwardedMetadata(r),
		req,
	)
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to request telegram verification")
		return
	}

	responseWriter.JSONResponse(verification, http.StatusOK)
}
