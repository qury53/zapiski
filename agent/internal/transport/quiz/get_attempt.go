package quiz

import (
	"context"
	agentv1 "shared/pkg/proto/agent/v1"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	"github.com/qury53/GC_learn/platform/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *QuizTransport) GetAttempt(ctx context.Context, req *agentv1.GetAttemptRequest) (*agentv1.GetAttemptResponse, error) {

	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	attempt, answers, questions, err := t.service.GetAttempt(
		ctx,
		req.GetAttemptId(),
		userID,
	)
	if err != nil {
		return nil, status.Error(core_errors.RespondCode(err), err.Error())
	}

	return &agentv1.GetAttemptResponse{
		Attempt:   toProtoAttempt(attempt),
		Answers:   toProtoUserAnswers(answers),
		Questions: toProtoGradedQuestions(questions),
	}, nil

}
