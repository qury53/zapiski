package quiz

import (
	"context"
	agentV1 "shared/pkg/proto/agent/v1"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	"github.com/qury53/GC_learn/platform/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *QuizTransport) ListUserAttempts(ctx context.Context, req *agentV1.ListUserAttemptsRequest) (*agentV1.ListUserAttemptsResponse, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	attempts, err := t.service.ListAttemptsUser(ctx, userID, req.GetLimit(), req.GetOffset())
	if err != nil {
		return nil, status.Error(core_errors.RespondCode(err), err.Error())
	}
	return &agentV1.ListUserAttemptsResponse{
		Attempts: toProtoListAttempts(attempts),
	}, nil
}
