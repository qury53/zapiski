package transport

import (
	"context"
	goalv1 "shared/pkg/proto/goal/v1"

	"github.com/qury53/GC_learn/goal/internal/domain"
	"github.com/qury53/GC_learn/platform/auth"
	"github.com/qury53/GC_learn/platform/errors"
	"github.com/qury53/GC_learn/platform/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *GoalTransport) PatchGoal(
	ctx context.Context,
	req *goalv1.PatchGoalRequest,
) (*goalv1.PatchGoalResponse, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	patch := ToPatch(req)
	goal, err := t.goalService.PatchGoal(ctx, req.GetId(), userID, patch)
	if err != nil {
		return nil, errors.ToGRPCError(err)
	}

	return ToPatchGoal(&goal), nil

}

func ToPatch(req *goalv1.PatchGoalRequest) domain.GoalPatch {
	return domain.GoalPatch{
		Title:       types.ToNullableFromPtr(req.Title),
		Description: types.ToNullableFromPtr(req.Description),
		Completed:   types.ToNullableFromPtr(req.Completed),
		Reminder:    types.ToNullableFromPtr(req.Reminder),
		RemindAt:    types.TimestampToNullable(req.RemindAt),
	}
}
