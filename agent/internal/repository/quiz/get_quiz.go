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
	var (
		quiz         domain.Quiz
		source       string
		status       string
		difficulty   string
		questionType string
	)

	row := r.pool.QueryRow(ctx, `
		SELECT
			id,
			version,
			user_id,
			note_id,
			document_id,
			source::text,
			status::text,
			title,
			difficulty::text,
			question_count
		FROM zapiski.quizzes
		WHERE id = $1 AND user_id = $2
	`, quizID, userID)

	if err := row.Scan(
		&quiz.Id,
		&quiz.Version,
		&quiz.UserId,
		&quiz.NoteId,
		&quiz.DocumentId,
		&source,
		&status,
		&quiz.Title,
		&difficulty,
		&quiz.QuestionCount,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Quiz{}, fmt.Errorf("get quiz repository: %w", core_errors.ErrNotFound)
		}

		return domain.Quiz{}, fmt.Errorf("get quiz repository: scan error: %w", err)
	}

	quiz.Source = domain.ParseQuizSource(source)
	quiz.Status = domain.ParseQuizStatus(status)
	quiz.Difficulty = difficulty

	rows, err := r.pool.Query(ctx, `
		SELECT question_id, position, type::text, quest, points
		FROM zapiski.questions
		WHERE quiz_id = $1
		ORDER BY position
	`, quiz.Id)
	if err != nil {
		return domain.Quiz{}, fmt.Errorf("get quiz questions: %w", err)
	}

	for rows.Next() {
		var question domain.Question

		if err := rows.Scan(
			&question.Id,
			&question.Position,
			&questionType,
			&question.Quest,
			&question.Points,
		); err != nil {
			rows.Close()
			return domain.Quiz{}, fmt.Errorf("scan quiz question: %w", err)
		}

		question.Type = questionType
		quiz.Questions = append(quiz.Questions, question)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return domain.Quiz{}, fmt.Errorf("iterate quiz questions: %w", err)
	}

	rows.Close()

	for i := range quiz.Questions {
		optionRows, err := r.pool.Query(ctx, `
			SELECT option_id, position, answer
			FROM zapiski.options
			WHERE question_id = $1
			ORDER BY position
		`, quiz.Questions[i].Id)
		if err != nil {
			return domain.Quiz{}, fmt.Errorf("get question options: %w", err)
		}

		for optionRows.Next() {
			var option domain.Option

			if err := optionRows.Scan(
				&option.Id,
				&option.Position,
				&option.Answer,
			); err != nil {
				optionRows.Close()
				return domain.Quiz{}, fmt.Errorf("scan question option: %w", err)
			}

			quiz.Questions[i].Options = append(quiz.Questions[i].Options, option)
		}

		if err := optionRows.Err(); err != nil {
			optionRows.Close()
			return domain.Quiz{}, fmt.Errorf("iterate question options: %w", err)
		}

		optionRows.Close()
	}

	return quiz, nil
}
