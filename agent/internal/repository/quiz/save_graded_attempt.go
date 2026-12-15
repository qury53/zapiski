package quiz

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (r *QuizRepository) SaveGradedAttempt(
	ctx context.Context,
	attempt domain.Attempt,
	questions []domain.GradedQuestion,
) error {
	if attempt.Id <= 0 || attempt.UserId <= 0 {
		return fmt.Errorf("save graded attempt: invalid attempt: %w", core_errors.ErrInvalidArgument)
	}

	if attempt.EarnedPoints == nil || attempt.MaxPoints == nil || attempt.ScoredPercent == nil {
		return fmt.Errorf("save graded attempt: missing totals: %w", core_errors.ErrInvalidArgument)
	}

	finishedAt := attempt.FinishedAt
	if finishedAt == nil {
		now := time.Now()
		finishedAt = &now
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("save graded attempt: begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		UPDATE zapiski.attempts
		SET status = 'submitted',
		    finished_at = $6,
		    earned_points = $3,
		    max_points = $4,
		    scored_percent = $5
		WHERE attempt_id = $1
		  AND user_id = $2
		  AND status = 'in-progress'
	`, attempt.Id, attempt.UserId, *attempt.EarnedPoints, *attempt.MaxPoints, *attempt.ScoredPercent, *finishedAt)
	if err != nil {
		return fmt.Errorf("save graded attempt: update attempt: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("save graded attempt: attempt not found: %w", core_errors.ErrNotFound)
	}

	for _, question := range questions {
		var textAnswer any
		if trimmed := strings.TrimSpace(question.TextAnswer); trimmed != "" {
			textAnswer = trimmed
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO zapiski.attempt_answers (
				attempt_id,
				question_id,
				text_answer,
				is_correct,
				points_awarded
			)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (attempt_id, question_id)
			DO UPDATE SET
				text_answer = COALESCE(EXCLUDED.text_answer, zapiski.attempt_answers.text_answer),
				is_correct = EXCLUDED.is_correct,
				points_awarded = EXCLUDED.points_awarded
		`, attempt.Id, question.QuestionId, textAnswer, question.IsCorrect, question.PointsAwarded); err != nil {
			return fmt.Errorf("save graded attempt: save question: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("save graded attempt: commit: %w", err)
	}

	return nil
}
