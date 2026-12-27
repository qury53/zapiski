package goal

import (
	"context"

	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/logger"
)

type GoalService interface {
	CreateGoal(ctx context.Context, req ports.CreateGoalRequest) (ports.Goal, error)
	GetGoal(ctx context.Context, id int64) (ports.Goal, error)
	ListGoals(ctx context.Context) (ports.ListGoalsResponse, error)
	UpdateGoal(ctx context.Context, id int64, req ports.UpdateGoalRequest) (ports.Goal, error)
	DeleteGoal(ctx context.Context, id int64) error
	GetTelegramChatID(ctx context.Context) (*int64, error)
	SetTelegramChatID(ctx context.Context, req ports.SetTelegramChatRequest) (*int64, error)
	RequestTelegramVerification(
		ctx context.Context,
		req ports.TelegramVerificationRequest,
	) (ports.TelegramVerification, error)
}

type GoalTransport struct {
	service GoalService
	log     *logger.Logger
}

func NewGoalTransport(service GoalService, log *logger.Logger) *GoalTransport {
	return &GoalTransport{service: service, log: log}
}
