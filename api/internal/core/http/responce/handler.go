package core_http_response

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	core_errors "github.com/qury53/GC_learn/api/internal/core/errors"
	"github.com/qury53/GC_learn/platform/logger"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type HTTPResponseHandler struct {
	log *logger.Logger
	rw  http.ResponseWriter
}

func NewHTTPResponseHandler(log *logger.Logger, rw http.ResponseWriter) *HTTPResponseHandler {
	return &HTTPResponseHandler{log: log, rw: rw}
}

func (h *HTTPResponseHandler) JSONResponse(responseBody any, statusCode int) {
	h.rw.Header().Set("Content-Type", "application/json")
	h.rw.WriteHeader(statusCode)
	if err := json.NewEncoder(h.rw).Encode(&responseBody); err != nil && h.log != nil {
		h.log.Error("write HTTP response", slog.Any("error", err))
	}
}

func (h *HTTPResponseHandler) PanicResponse(p any, msg string) {
	statusCode := http.StatusInternalServerError
	err := fmt.Errorf("unexpected panic: %v", p)
	if h.log != nil {
		h.log.Error(msg, slog.Any("error", err))
	}
	h.errorResponse(statusCode, err, msg)
}

func (h *HTTPResponseHandler) ErrorResponse(err error, msg string) {
	statusCode, level := errorStatus(err)

	if h.log != nil {
		attrs := []any{slog.Any("error", err)}
		h.log.Log(contextBackground(), level, msg, attrs...)
	}
	h.errorResponse(statusCode, err, msg)
}

func errorStatus(err error) (int, slog.Level) {
	var maxBytesError *http.MaxBytesError

	switch {
	case errors.As(err, &maxBytesError):
		return http.StatusRequestEntityTooLarge, slog.LevelWarn
	case errors.Is(err, core_errors.ErrInvalidArgument):
		return http.StatusBadRequest, slog.LevelWarn
	case errors.Is(err, core_errors.ErrUnauthorized):
		return http.StatusUnauthorized, slog.LevelWarn
	case errors.Is(err, core_errors.ErrNotFound):
		return http.StatusNotFound, slog.LevelDebug
	case errors.Is(err, core_errors.ErrConflict):
		return http.StatusConflict, slog.LevelWarn
	}

	if grpcStatus, ok := status.FromError(err); ok {
		switch grpcStatus.Code() {
		case codes.InvalidArgument, codes.OutOfRange:
			return http.StatusBadRequest, slog.LevelWarn
		case codes.Unauthenticated:
			return http.StatusUnauthorized, slog.LevelWarn
		case codes.PermissionDenied:
			return http.StatusForbidden, slog.LevelWarn
		case codes.NotFound:
			return http.StatusNotFound, slog.LevelDebug
		case codes.AlreadyExists, codes.Aborted:
			return http.StatusConflict, slog.LevelWarn
		case codes.FailedPrecondition:
			return http.StatusPreconditionFailed, slog.LevelWarn
		case codes.ResourceExhausted:
			return http.StatusTooManyRequests, slog.LevelWarn
		case codes.Unimplemented:
			return http.StatusNotImplemented, slog.LevelWarn
		case codes.Unavailable:
			return http.StatusServiceUnavailable, slog.LevelWarn
		case codes.DeadlineExceeded:
			return http.StatusGatewayTimeout, slog.LevelWarn
		}
	}

	return http.StatusInternalServerError, slog.LevelError
}

func contextBackground() context.Context { return context.Background() }

func (h *HTTPResponseHandler) errorResponse(statusCode int, err error, msg string) {
	h.rw.Header().Set("Content-Type", "application/json")
	h.rw.WriteHeader(statusCode)
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}
	_ = json.NewEncoder(h.rw).Encode(map[string]string{"message": msg, "error": errMsg})
}
