package repository

import (
	"context"
	"fmt"
)

// MarkReminded помечает напоминания опубликованными в RabbitMQ.
// Это защищает планировщик от повторной публикации на следующем тике.
func (r *GoalRepository) MarkReminded(
	ctx context.Context,
	goalIDs []int64,
) error {
	if len(goalIDs) == 0 {
		return nil
	}

	const query = `
		UPDATE zapiski.goals
		SET reminder_sent_at = now()
		WHERE id = ANY($1)
			AND reminder_sent_at IS NULL;
	`

	if _, err := r.pool.Exec(ctx, query, goalIDs); err != nil {
		return fmt.Errorf("mark goals reminded: %w", err)
	}

	return nil
}
