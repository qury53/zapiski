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

func (t *QuizTransport) GetQuiz(
	ctx context.Context,
	req *agentv1.GetQuizRequest,
) (*agentv1.Quiz, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	quiz, err := t.service.GetQuiz(ctx, req.GetQuizId(), userID)
	if err != nil {
		t.log.Warn("get quiz error", slog.Any("error", err))

		return nil, status.Error(core_errors.RespondCode(err), err.Error())
	}

	return toProtoQuiz(quiz), nil
}
