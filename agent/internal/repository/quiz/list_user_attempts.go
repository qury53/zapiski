package quiz

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

func (r *QuizRepository) ListAttemptsUser(
	ctx context.Context,
	userId int64,
	limit int32,
	offset int32,
) ([]domain.Attempt, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT
			attempt_id,
			user_id,
			quiz_id,
			status::text,
			started_at,
			finished_at,
			earned_points,
			max_points,
			scored_percent
		FROM zapiski.attempts
		WHERE user_id = $1
		ORDER BY started_at DESC, attempt_id DESC
		LIMIT $2 OFFSET $3
	`, userId, limit, offset)

	if err != nil {
		return nil, fmt.Errorf("list attempts: query: %w", err)
	}
	defer rows.Close()

	attempts := make([]domain.Attempt, 0)

	for rows.Next() {
		var attempt domain.Attempt
		var status string

		var finishedAt sql.NullTime
		var earnedPoints sql.NullInt32
		var maxPoints sql.NullInt32
		var scoredPercent sql.NullFloat64

		if err := rows.Scan(
			&attempt.Id,
			&attempt.UserId,
			&attempt.QuizId,
			&status,
			&attempt.StartedAt,
			&finishedAt,
			&earnedPoints,
			&maxPoints,
			&scoredPercent,
		); err != nil {
			return nil, fmt.Errorf("list attempts: scan: %w", err)
		}

		switch status {
		case "in-progress":
			attempt.Status = domain.AttemptStatusInProgress
		case "submitted":
			attempt.Status = domain.AttemptStatusSubmitted
		case "abandoned":
			attempt.Status = domain.AttemptStatusAbandoned
		default:
			attempt.Status = domain.AttemptStatusUnspecified
		}

		if finishedAt.Valid {
			attempt.FinishedAt = &finishedAt.Time
		}

		if earnedPoints.Valid {
			attempt.EarnedPoints = &earnedPoints.Int32
		}

		if maxPoints.Valid {
			attempt.MaxPoints = &maxPoints.Int32
		}

		if scoredPercent.Valid {
			attempt.ScoredPercent = &scoredPercent.Float64
		}

		attempts = append(attempts, attempt)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list attempts: iterate: %w", err)
	}

	return attempts, nil
}
