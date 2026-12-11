package quiz

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (r *QuizRepository) GetQuiz(
	ctx context.Context,
	quizID int64,
	userID int64,
) (domain.Quiz, error) {

	var quizModel QuizModel

	row := r.pool.QueryRow(ctx, `SELECT  id, version, user_id, note_id, document_id, source, status, title, difficulty, question_count 
     FROM zapiski.quizzes WHERE id = $1 AND user_id = $2`, quizID, userID)

	if err := row.Scan(
		&quizModel.ID,
		&quizModel.Version,
		&quizModel.UserID,
		&quizModel.NoteID,
		&quizModel.DocumentID,
		&quizModel.Source,
		&quizModel.Status,
		&quizModel.Title,
		&quizModel.Difficulty,
		&quizModel.QuestionCount,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Quiz{}, fmt.Errorf("get quiz repository: %w", core_errors.ErrNotFound)
		}

		return domain.Quiz{}, fmt.Errorf("get quiz repository: scan error: %w", err)
	}

	return modelToDomain(quizModel), nil
}
