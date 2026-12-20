package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/qury53/GC_learn/goal/internal/domain"
	"github.com/qury53/GC_learn/platform/errors"
)

func (s *GoalService) CreateGoal(
	ctx context.Context,
	goal domain.Goal,
) (domain.Goal, error) {
	if goal.UserID < 1 {
		return domain.Goal{}, fmt.Errorf(
			"create goal: userID has to be positive: %w",
			errors.ErrInvalidArgument,
		)
	}

	if err := goal.Validate(); err != nil {
		return domain.Goal{}, fmt.Errorf("create goal validation :%w", err)
	}

	if err := goal.ValidateRemindAtFuture(); err != nil {
		return domain.Goal{}, fmt.Errorf("create goal validation :%w", err)
	}

	goal, err := s.goalRepository.CreateGoal(ctx, goal)
	if err != nil {
		return domain.Goal{}, fmt.Errorf("create goal: %w", err)
	}

	// Список целей пользователя мог закешироваться до создания — сбрасываем его.
	if err := s.cacheClient.Del(ctx, s.goalsCacheKey(goal.UserID)); err != nil {
		s.log.Debug(
			"cache del error",
			slog.Any("error", err),
		)
	}

	if err := s.cacheClient.Set(ctx, s.goalCacheKey(goal.UserID, goal.ID), goal); err != nil {
		s.log.Debug(
			"cache set error",
			slog.Any("error", err),
		)
	}

	return goal, nil
}
