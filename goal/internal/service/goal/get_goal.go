package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/qury53/GC_learn/goal/internal/domain"
	"github.com/qury53/GC_learn/platform/errors"
)

func (s *GoalService) GetGoal(
	ctx context.Context,
	id int64,
	userID int64,
) (domain.Goal, error) {
	if id < 1 {
		return domain.Goal{}, fmt.Errorf("id has to be positive: %w", errors.ErrInvalidArgument)
	}

	if userID < 1 {
		return domain.Goal{}, fmt.Errorf("userID has to be positive: %w", errors.ErrInvalidArgument)
	}

	cacheKey := s.goalCacheKey(userID, id)

	var goal domain.Goal
	hit, err := s.cacheClient.Get(ctx, cacheKey, &goal)
	if err != nil {
		s.log.Debug(
			"cache get error",
			slog.Any("error", err),
		)
	}

	if hit && goal.UserID == userID {
		return goal, nil
	}

	goal, err = s.goalRepository.GetGoal(ctx, id, userID)
	if err != nil {
		return domain.Goal{}, fmt.Errorf("get goal: %w", err)
	}

	if err := s.cacheClient.Set(ctx, cacheKey, goal); err != nil {
		s.log.Debug(
			"cache set error",
			slog.Any("error", err),
		)
	}

	return goal, nil
}
