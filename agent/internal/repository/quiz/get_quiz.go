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

	var quiz domain.Quiz

	row := r.pool.QueryRow(ctx, `SELECT  id, version, user_id, note_id, document_id, source, status, title, difficulty, question_count 
     FROM zapiski.quizzes WHERE id = $1 AND user_id = $2 RETURNING id, version, user_id, note_id, document_id, source, status, title,difficulty, question_count`, quizID, userID)

	if err := row.Scan(
		&quiz.Id,
		&quiz.Version,
		&quiz.UserId,
		&quiz.NoteId,
		&quiz.DocumentId,
		&quiz.Source,
		&quiz.Status,
		&quiz.Title,
		&quiz.Difficulty,
		&quiz.QuestionCount,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Quiz{}, fmt.Errorf("get quiz repository: %w", core_errors.ErrNotFound)
		}

		return domain.Quiz{}, fmt.Errorf("get quiz repository: scan error: %w", err)
	}

	for i := range quiz.Questions {

		row = r.pool.QueryRow(ctx, `SELECT * FROM zapiski.questions WHERE quiz_id = $1`, quiz.Id)
		_ = row.Scan(&quiz.Questions[i].Id, &quiz.Questions[i].Position, &quiz.Questions[i].Type, &quiz.Questions[i].Quest, &quiz.Questions[i].Points)

		for j := range quiz.Questions[i].Options {
			row = r.pool.QueryRow(ctx, `SELECT * FROM zapiski.options WHERE question_id = $1`, quiz.Questions[i].Id)
			_ = row.Scan(&quiz.Questions[i].Options[j].Id, &quiz.Questions[i].Options[j].Position, &quiz.Questions[i].Options[j].Answer)
		}
	}

	return quiz, nil
}
