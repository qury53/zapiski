package quiz

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

func (r *QuizRepository) StartAttempt(
	ctx context.Context,
	attempt domain.Attempt,
) (int64, error) {

	var attemptId int64

	if err := r.pool.QueryRow(
		ctx,
		`
	INSERT INTO zapiski.attempts (user_id, quiz_id, status)
	VALUES ($1, $2, $3::zapiski.attempt_status)
	RETURNING attempt_id`,
		attempt.UserId,
		attempt.QuizId,
		attempt.Status.String(),
	).Scan(&attemptId); err != nil {
		return 0, fmt.Errorf("start attempt repository: %w", err)
	}

	return attemptId, nil
}
