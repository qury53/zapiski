package quiz

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (r *QuizRepository) SubmitAnswer(
	ctx context.Context,
	userID int64,
	attemptID int64,
	questionID int64,
	selectedOptions []int64,
	textAnswer string,
) error {
	if userID <= 0 || attemptID <= 0 || questionID <= 0 {
		return fmt.Errorf("submit answer: invalid identifiers: %w", core_errors.ErrInvalidArgument)
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("submit answer: begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var quizID int64
	if err := tx.QueryRow(ctx, `
		SELECT quiz_id
		FROM zapiski.attempts
		WHERE attempt_id = $1
		  AND user_id = $2
		  AND status = 'in-progress'
		FOR UPDATE
	`, attemptID, userID).Scan(&quizID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("submit answer: attempt not found: %w", core_errors.ErrNotFound)
		}

		return fmt.Errorf("submit answer: get attempt: %w", err)
	}

	var belongs bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM zapiski.questions
			WHERE question_id = $1 AND quiz_id = $2
		)
	`, questionID, quizID).Scan(&belongs); err != nil {
		return fmt.Errorf("submit answer: check question: %w", err)
	}

	if !belongs {
		return fmt.Errorf("submit answer: question not found: %w", core_errors.ErrNotFound)
	}

	uniqueOptions := make([]int64, 0, len(selectedOptions))
	seen := make(map[int64]struct{}, len(selectedOptions))

	for _, optionID := range selectedOptions {
		if optionID <= 0 {
			return fmt.Errorf("submit answer: invalid option id: %w", core_errors.ErrInvalidArgument)
		}
		if _, ok := seen[optionID]; ok {
			continue
		}
		seen[optionID] = struct{}{}
		uniqueOptions = append(uniqueOptions, optionID)
	}

	if len(uniqueOptions) > 0 {
		var validCount int64
		if err := tx.QueryRow(ctx, `
			SELECT COUNT(*)
			FROM zapiski.options
			WHERE question_id = $1 AND option_id = ANY($2::bigint[])
		`, questionID, uniqueOptions).Scan(&validCount); err != nil {
			return fmt.Errorf("submit answer: validate options: %w", err)
		}

		if validCount != int64(len(uniqueOptions)) {
			return fmt.Errorf("submit answer: option does not belong to question: %w", core_errors.ErrInvalidArgument)
		}
	}

	var storedText any
	if trimmed := strings.TrimSpace(textAnswer); trimmed != "" {
		storedText = trimmed
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO zapiski.attempt_answers (attempt_id, question_id, text_answer)
		VALUES ($1, $2, $3)
		ON CONFLICT (attempt_id, question_id)
		DO UPDATE SET
			text_answer = EXCLUDED.text_answer,
			is_correct = NULL,
			points_awarded = NULL
	`, attemptID, questionID, storedText); err != nil {
		return fmt.Errorf("submit answer: upsert answer: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		DELETE FROM zapiski.attempt_selected_options
		WHERE attempt_id = $1 AND question_id = $2
	`, attemptID, questionID); err != nil {
		return fmt.Errorf("submit answer: clear selected options: %w", err)
	}

	for _, optionID := range uniqueOptions {
		if _, err := tx.Exec(ctx, `
			INSERT INTO zapiski.attempt_selected_options (attempt_id, question_id, option_id)
			VALUES ($1, $2, $3)
		`, attemptID, questionID, optionID); err != nil {
			return fmt.Errorf("submit answer: insert selected option: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("submit answer: commit: %w", err)
	}

	return nil
}
