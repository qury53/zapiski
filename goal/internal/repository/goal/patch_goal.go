package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/qury53/GC_learn/goal/internal/domain"
	platform_err "github.com/qury53/GC_learn/platform/errors"
)

func (r *GoalRepository) PatchGoal(
	ctx context.Context,
	id int64,
	userID int64,
	goal domain.Goal,
) (domain.Goal, error) {
	const query = `
	UPDATE zapiski.goals 
	SET
		title=$1,
		description=$2,
		completed=$3,
		reminder=$4,
		remind_at=$5,
		reminder_sent_at = CASE
			WHEN remind_at IS DISTINCT FROM $5 THEN NULL
			ELSE reminder_sent_at
		END,
		updated_at=now(),
		version=version+1
	WHERE id = $6 AND user_id = $7 AND deleted_at IS NULL
	RETURNING ` + goalColumns

	row := r.pool.QueryRow(
		ctx,
		query,
		goal.Title,
		goal.Description,
		goal.Completed,
		goal.Reminder,
		goal.RemindAt,
		id,
		userID,
	)

	model, err := scanGoal(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Goal{}, fmt.Errorf("goal not found: %w", platform_err.ErrNotFound)
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23503":
				return domain.Goal{}, fmt.Errorf("%w: parent or user not found", platform_err.ErrNotFound)
			case "23514":
				return domain.Goal{}, fmt.Errorf("%w: invalid goal data", platform_err.ErrInvalidArgument)
			}
		}

		return domain.Goal{}, fmt.Errorf("scan err: %w", err)
	}

	return ToDomain(model), nil
}
