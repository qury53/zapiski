package repository

import (
	"context"
	"errors"
	"fmt"

	platform_err "github.com/qury53/GC_learn/platform/errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/qury53/GC_learn/goal/internal/domain"
)

func (r *GoalRepository) CreateGoal(
	ctx context.Context,
	goal domain.Goal,
) (domain.Goal, error) {
	const query = `INSERT INTO zapiski.goals (
		parent_id,
		user_id,
		title,
		description,
		completed,
		reminder,
		remind_at
	)
	VALUES ($1, $2, $3, $4, $5, $6, $7)
	RETURNING ` + goalColumns

	row := r.pool.QueryRow(
		ctx,
		query,
		goal.ParentID,
		goal.UserID,
		goal.Title,
		goal.Description,
		goal.Completed,
		goal.Reminder,
		goal.RemindAt,
	)

	model, err := scanGoal(row)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23503":
				return domain.Goal{}, fmt.Errorf("%w: parent or user not found", platform_err.ErrNotFound)
			case "23514":
				return domain.Goal{}, fmt.Errorf("%w: invalid goal data", platform_err.ErrInvalidArgument)
			}
		}

		return domain.Goal{}, fmt.Errorf("scan error: %w", err)
	}

	return ToDomain(model), nil
}
