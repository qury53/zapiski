package repository

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/goal/internal/domain"
)

func (r *GoalRepository) GetGoals(
	ctx context.Context,
	userID int64,
) ([]domain.Goal, error) {
	const query = `SELECT ` + goalColumns + `
	 FROM zapiski.goals
	 WHERE user_id = $1 AND deleted_at IS NULL
	 ORDER BY id;`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("goals error: %w", err)
	}

	defer rows.Close()

	var models []GoalModel
	for rows.Next() {
		model, err := scanGoal(rows)
		if err != nil {
			return nil, fmt.Errorf("goal error: %w", err)
		}

		models = append(models, model)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("goal rows err: %w", err)
	}

	return ToDomains(models), nil
}
