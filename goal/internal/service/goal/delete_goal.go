package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/qury53/GC_learn/platform/errors"
)

func (s *GoalService) DeleteGoal(
	ctx context.Context,
	id int64,
	userID int64,
) error {
	if id < 1 {
		return fmt.Errorf("id has to be positive: %w", errors.ErrInvalidArgument)
	}

	if userID < 1 {
		return fmt.Errorf("userID has to be positive: %w", errors.ErrInvalidArgument)
	}

	err := s.goalRepository.DeleteGoal(ctx, id, userID)
	if err != nil {
		return fmt.Errorf("failed to delete goal: %w", err)
	}

	if err := s.cacheClient.Del(ctx, s.goalCacheKey(userID, id)); err != nil {
		s.log.Debug(
			"cache del error",
			slog.Any("error", err),
		)
	}

	if err := s.cacheClient.Del(ctx, s.goalsCacheKey(userID)); err != nil {
		s.log.Debug(
			"cache del error",
			slog.Any("error", err),
		)
	}

	return nil
}
