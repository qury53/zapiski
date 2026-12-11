package quiz

import (
	"context"
	"log/slog"

	agentv1 "shared/pkg/proto/agent/v1"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	"github.com/qury53/GC_learn/platform/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *QuizTransport) StartAttempt(
	ctx context.Context,
	req *agentv1.StartAttemptRequest,
) (*agentv1.StartAttemptResponse, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	attemptID, err := t.service.StartAttempt(ctx, req.GetQuizId(), userID)
	if err != nil {
		t.log.Warn("start attempt error", slog.Any("error", err))

		return nil, status.Error(core_errors.RespondCode(err), err.Error())
	}

	return &agentv1.StartAttemptResponse{AttemptId: attemptID}, nil
}
