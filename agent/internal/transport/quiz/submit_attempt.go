package quiz

import (
	"context"
	agentv1 "shared/pkg/proto/agent/v1"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	"github.com/qury53/GC_learn/platform/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *QuizTransport) SubmitAttempt(ctx context.Context, req *agentv1.SubmitAttemptRequest) (*agentv1.SubmitAttemptResponse, error) {

	userId, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	attempt, graded, err := t.service.SubmitAttempt(ctx, userId, req.GetAttemptId())
	if err != nil {
		return nil, status.Error(core_errors.RespondCode(err), err.Error())
	}

	return &agentv1.SubmitAttemptResponse{
		Attempt:   toProtoAttempt(attempt),
		Questions: toProtoGradedQuestions(graded),
	}, nil
}
