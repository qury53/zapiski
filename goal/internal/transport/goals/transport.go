package transport

import (
	"context"
	goalv1 "shared/pkg/proto/goal/v1"

	"github.com/qury53/GC_learn/goal/internal/domain"
)

type GoalTransport struct {
	*goalv1.UnimplementedGoalServiceServer
	goalService GoalService
}

func NewGoalTransport(goalService GoalService) *GoalTransport {
	return &GoalTransport{
		UnimplementedGoalServiceServer: &goalv1.UnimplementedGoalServiceServer{},
		goalService:                    goalService,
	}
}

type GoalService interface {
	CreateGoal(ctx context.Context, goal domain.Goal) (domain.Goal, error)
	GetGoal(ctx context.Context, id int64, userID int64) (domain.Goal, error)
	GetGoals(ctx context.Context, userID int64) ([]domain.Goal, error)
	PatchGoal(
		ctx context.Context,
		id int64,
		userID int64,
		patch domain.GoalPatch,
	) (domain.Goal, error)
	DeleteGoal(ctx context.Context, id int64, userID int64) error
	GetTelegramChatID(ctx context.Context, userID int64) (*int64, error)
	SetTelegramChatID(ctx context.Context, userID int64, chatID *int64) (*int64, error)
	RequestTelegramVerification(
		ctx context.Context,
		userID int64,
		telegramID int64,
	) (domain.TelegramVerification, error)
}
