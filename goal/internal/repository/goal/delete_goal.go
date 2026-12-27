package repository

import (
	"context"
	"fmt"

	platform_err "github.com/qury53/GC_learn/platform/errors"
)

func (r *GoalRepository) DeleteGoal(
	ctx context.Context,
	id int64,
	userID int64,
) error {
	const query = `
		UPDATE zapiski.goals
		SET deleted_at = now(),
				updated_at = now(),
				version = version + 1
		WHERE id = $1
			AND user_id = $2
			AND deleted_at IS NULL;
	`

	cmdTag, err := r.pool.Exec(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("delete goal error: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("goal not found: %w", platform_err.ErrNotFound)
	}

	return nil
}
