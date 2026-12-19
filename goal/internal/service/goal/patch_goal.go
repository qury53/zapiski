package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/qury53/GC_learn/goal/internal/domain"
	"github.com/qury53/GC_learn/platform/errors"
)

func (s *GoalService) PatchGoal(
	ctx context.Context,
	id int64,
	userID int64,
	patch domain.GoalPatch,
) (domain.Goal, error) {
	if id < 1 {
		return domain.Goal{}, fmt.Errorf("id has to be positive: %w", errors.ErrInvalidArgument)
	}

	if userID < 1 {
		return domain.Goal{}, fmt.Errorf("userID has to be positive: %w", errors.ErrInvalidArgument)
	}

	goal, err := s.goalRepository.GetGoal(ctx, id, userID)
	if err != nil {
		return domain.Goal{}, fmt.Errorf("patch goal: %w", err)
	}

	if err := goal.ApplyPatch(patch); err != nil {
		return domain.Goal{}, fmt.Errorf("failed to apply patch: %w", err)
	}

	if err := goal.Validate(); err != nil {
		return domain.Goal{}, fmt.Errorf("patched goal is not validated: %w", err)
	}

	// Проверяем будущее только для нового/изменённого напоминания:
	// иначе нельзя было бы отредактировать цель с уже наступившим remind_at.
	if patch.Reminder.Set || patch.RemindAt.Set {
		if err := goal.ValidateRemindAtFuture(); err != nil {
			return domain.Goal{}, fmt.Errorf("patched goal is not validated: %w", err)
		}
	}

	goal, err = s.goalRepository.PatchGoal(ctx, id, userID, goal)
	if err != nil {
		return domain.Goal{}, fmt.Errorf("patch goal: %w", err)
	}

	if err := s.cacheClient.Set(ctx, s.goalCacheKey(userID, id), goal); err != nil {
		s.log.Debug(
			"cache set error",
			slog.Any("error", err),
		)
	}

	if err := s.cacheClient.Del(ctx, s.goalsCacheKey(userID)); err != nil {
		s.log.Debug(
			"cache del error",
			slog.Any("error", err),
		)
	}

	return goal, nil
}
