package quiz

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

func (r *QuizRepository) GetAttemptForGrading(
	ctx context.Context,
	userID int64,
	attemptID int64,
) (domain.Attempt, []domain.QuestionForGrading, error) {

	var attempt domain.Attempt

	err := r.pool.QueryRow(ctx, `
		SELECT attempt_id, quiz_id, started_at
		FROM zapiski.attempts
		WHERE attempt_id = $1
		  AND user_id = $2
		  AND status = 'in-progress'
	`, attemptID, userID).Scan(
		&attempt.Id,
		&attempt.QuizId,
		&attempt.StartedAt,
	)

	if err != nil {
		return domain.Attempt{}, nil,
			fmt.Errorf("get attempt: %w", err)
	}

	attempt.UserId = userID
	attempt.Status = domain.AttemptStatusInProgress

	rows, err := r.pool.Query(ctx, `
		SELECT question_id, position, type::text, quest, points
		FROM zapiski.questions
		WHERE quiz_id = $1
		ORDER BY position
	`, attempt.QuizId)

	if err != nil {
		return domain.Attempt{}, nil,
			fmt.Errorf("get questions: %w", err)
	}

	var questions []domain.QuestionForGrading

	for rows.Next() {
		var question domain.QuestionForGrading

		if err := rows.Scan(
			&question.QuestionID,
			&question.Position,
			&question.Type,
			&question.Quest,
			&question.MaxPoints,
		); err != nil {
			rows.Close()
			return domain.Attempt{}, nil,
				fmt.Errorf("scan question: %w", err)
		}

		questions = append(questions, question)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return domain.Attempt{}, nil,
			fmt.Errorf("iterate questions: %w", err)
	}

	rows.Close()

	for i := range questions {
		err := r.pool.QueryRow(ctx, `
			SELECT COALESCE(text_answer, '')
			FROM zapiski.attempt_answers
			WHERE attempt_id = $1 AND question_id = $2
		`, attemptID, questions[i].QuestionID).Scan(
			&questions[i].TextAnswer,
		)

		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return domain.Attempt{}, nil,
				fmt.Errorf("get text answer: %w", err)
		}
	}

	for i := range questions {
		optionRows, err := r.pool.Query(ctx, `
			SELECT option_id, position, answer, is_correct
			FROM zapiski.options
			WHERE question_id = $1
			ORDER BY position
		`, questions[i].QuestionID)

		if err != nil {
			return domain.Attempt{}, nil,
				fmt.Errorf("get options: %w", err)
		}

		for optionRows.Next() {
			var option domain.OptionForGrading

			if err := optionRows.Scan(
				&option.OptionID,
				&option.Position,
				&option.Answer,
				&option.IsCorrect,
			); err != nil {
				optionRows.Close()
				return domain.Attempt{}, nil,
					fmt.Errorf("scan option: %w", err)
			}

			questions[i].Options = append(
				questions[i].Options, option,
			)
		}

		if err := optionRows.Err(); err != nil {
			optionRows.Close()
			return domain.Attempt{}, nil,
				fmt.Errorf("iterate options: %w", err)
		}

		optionRows.Close()


		selectedRows, err := r.pool.Query(ctx, `
			SELECT option_id
			FROM zapiski.attempt_selected_options
			WHERE attempt_id = $1 AND question_id = $2
		`, attemptID, questions[i].QuestionID)

		if err != nil {
			return domain.Attempt{}, nil,
				fmt.Errorf("get selected options: %w", err)
		}

		for selectedRows.Next() {
			var selectedOptionID int64

			if err := selectedRows.Scan(&selectedOptionID); err != nil {
				selectedRows.Close()
				return domain.Attempt{}, nil,
					fmt.Errorf("scan selected option: %w", err)
			}

			for j := range questions[i].Options {
				if questions[i].Options[j].OptionID == selectedOptionID {
					questions[i].Options[j].WasSelected = true
					break
				}
			}
		}

		if err := selectedRows.Err(); err != nil {
			selectedRows.Close()
			return domain.Attempt{}, nil,
				fmt.Errorf("iterate selected options: %w", err)
		}

		selectedRows.Close()
	}

	return attempt, questions, nil
}
