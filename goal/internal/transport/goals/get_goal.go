package transport

import (
	"context"
	goalv1 "shared/pkg/proto/goal/v1"

	"github.com/qury53/GC_learn/platform/auth"
	"github.com/qury53/GC_learn/platform/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *GoalTransport) GetGoal(
	ctx context.Context,
	req *goalv1.GetGoalRequest,
) (*goalv1.GetGoalResponse, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	goal, err := t.goalService.GetGoal(
		ctx,
		req.GetId(),
		userID,
	)

	if err != nil {
		return nil, errors.ToGRPCError(err)
	}

	return ToGetGoal(&goal), nil
}
