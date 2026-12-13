package quiz

import (
	"context"
	"database/sql"
	"fmt"
)

func (r *QuizRepository) SubmitAnswer(ctx context.Context, userID int64, attemptId int64, questionId int64, selectedOptions []int64, textAnswer string) error {
	var exists bool

	row := r.pool.QueryRow(ctx, `SELECT EXISTS ( SELECT 1 FROM zapiski.attempts WHERE attempt_id = $1 AND user_id = $2)`, attemptId, userID)
	if err := row.Scan(&exists); err != nil {
		return fmt.Errorf("%w", err)
	}
	if !exists {
		return fmt.Errorf("%w", sql.ErrNoRows)
	}

	row = r.pool.QueryRow(ctx, `INSERT INTO zapiski.attempts_answers (attempt_id, question_id, text_answer) VALUES ($1, $2, $3)`, questionId, userID, textAnswer)

	for i := range selectedOptions {
		row = r.pool.QueryRow(ctx, `INSERT INTO zapiski.attempt_selected_options (attempt_id, question_id, option_id) VALUES ($1, $2, $3)`, questionId, userID, selectedOptions[i])
	}

	return nil
}
