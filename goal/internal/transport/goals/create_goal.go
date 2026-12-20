package transport

import (
	"context"
	goalv1 "shared/pkg/proto/goal/v1"
	"time"

	"github.com/qury53/GC_learn/goal/internal/domain"
	"github.com/qury53/GC_learn/platform/auth"
	"github.com/qury53/GC_learn/platform/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (t *GoalTransport) CreateGoal(
	ctx context.Context,
	req *goalv1.CreateGoalRequest,
) (*goalv1.CreateGoalResponse, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	goal, err := t.goalService.CreateGoal(ctx, createGoalToDomain(req, userID))
	if err != nil {
		return nil, errors.ToGRPCError(err)
	}

	return ToCreateGoal(&goal), nil
}

func createGoalToDomain(req *goalv1.CreateGoalRequest, userID int64) domain.Goal {
	return domain.NewGoalUninitialized(
		req.ParentId,
		userID,
		req.Title,
		req.Description,
		req.Completed,
		req.Reminder,
		ToTimePtr(req.RemindAt),
	)
}

func ToTimePtr(ts *timestamppb.Timestamp) *time.Time {
	if ts == nil {
		return nil
	}
	t := ts.AsTime()
	return &t
}
