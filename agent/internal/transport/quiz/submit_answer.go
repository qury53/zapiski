package quiz

import (
	"context"
	agentv1 "shared/pkg/proto/agent/v1"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	"github.com/qury53/GC_learn/platform/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *QuizTransport) SubmitAnswer(ctx context.Context, req *agentv1.SubmitAnswerRequest) (*agentv1.SubmitAnswerResponse, error) {

	userId, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	err := t.service.SubmitAnswer(ctx, userId, req.GetAttemptId(), req.GetQuestionId(), req.GetSelectedOptionIds(), req.GetTextAnswer())
	if err != nil {
		return nil, status.Error(core_errors.RespondCode(err), err.Error())
	}

	return &agentv1.SubmitAnswerResponse{}, nil
}
