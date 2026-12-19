package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/qury53/GC_learn/goal/internal/domain"
	"github.com/qury53/GC_learn/platform/errors"
)

func (s *GoalService) GetGoals(
	ctx context.Context,
	userID int64,
) ([]domain.Goal, error) {
	if userID < 1 {
		return nil, fmt.Errorf(
			"get goals: userID has to be positive: %w",
			errors.ErrInvalidArgument,
		)
	}

	cacheKey := s.goalsCacheKey(userID)

	var goals []domain.Goal

	hit, err := s.cacheClient.Get(ctx, cacheKey, &goals)
	if err != nil {
		s.log.Debug(
			"cache get error",
			slog.Any("error", err),
		)
	}

	if hit {
		return goals, nil
	}

	goals, err = s.goalRepository.GetGoals(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get goals: %w", err)
	}

	if err := s.cacheClient.Set(ctx, cacheKey, goals); err != nil {
		s.log.Debug(
			"cache set error",
			slog.Any("error", err),
		)
	}

	return goals, nil
}
