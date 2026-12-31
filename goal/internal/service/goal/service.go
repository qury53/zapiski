package service

import (
	"context"
	"strconv"
	"time"

	"github.com/qury53/GC_learn/goal/internal/domain"
	"github.com/qury53/GC_learn/platform/logger"
)

type GoalService struct {
	log            *logger.Logger
	goalRepository GoalRepository
	cacheClient    CacheClient
}

type GoalRepository interface {
	CreateGoal(ctx context.Context, goal domain.Goal) (domain.Goal, error)
	GetGoal(ctx context.Context, id int64, userID int64) (domain.Goal, error)
	GetGoals(ctx context.Context, userID int64) ([]domain.Goal, error)
	PatchGoal(
		ctx context.Context,
		id int64,
		userID int64,
		goal domain.Goal,
	) (domain.Goal, error)
	DeleteGoal(ctx context.Context, id int64, userID int64) error
	GetTelegramChatID(ctx context.Context, userID int64) (*int64, error)
	SetTelegramChatID(ctx context.Context, userID int64, chatID *int64) (*int64, error)
	CreateTelegramVerification(
		ctx context.Context,
		userID int64,
		telegramID int64,
		code string,
		expiresAt time.Time,
	) (domain.TelegramVerification, error)
}

type CacheClient interface {
	Get(ctx context.Context, key string, dst any) (bool, error)
	Set(ctx context.Context, key string, value any) error
	Del(ctx context.Context, key string) error
	GenerateCacheKey(args ...string) string
}

func NewGoalService(
	log *logger.Logger,
	goalRepository GoalRepository,
	cacheClient CacheClient,
) *GoalService {
	return &GoalService{
		log:            log,
		goalRepository: goalRepository,
		cacheClient:    cacheClient,
	}
}

func (s *GoalService) goalsCacheKey(userID int64) string {
	return s.cacheClient.GenerateCacheKey(
		"goals",
		"user_id",
		strconv.FormatInt(userID, 10),
	)
}

func (s *GoalService) goalCacheKey(userID, goalID int64) string {
	return s.cacheClient.GenerateCacheKey(
		"goals",
		"user_id",
		strconv.FormatInt(userID, 10),
		"id",
		strconv.FormatInt(goalID, 10),
	)
}
