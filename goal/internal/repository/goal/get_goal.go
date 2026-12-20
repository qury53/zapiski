package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	platform_err "github.com/qury53/GC_learn/platform/errors"

	"github.com/qury53/GC_learn/goal/internal/domain"
)

func (r *GoalRepository) GetGoal(
	ctx context.Context,
	id int64,
	userID int64,
) (domain.Goal, error) {
	const query = `SELECT ` + goalColumns + `
	 FROM zapiski.goals WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;`

	row := r.pool.QueryRow(ctx, query, id, userID)

	model, err := scanGoal(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Goal{}, fmt.Errorf("goal not found: %w", platform_err.ErrNotFound)
		}

		return domain.Goal{}, fmt.Errorf("goal error: %w", err)
	}

	return ToDomain(model), nil
}
