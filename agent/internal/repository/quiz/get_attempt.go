package quiz

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

func (r *QuizRepository) GetAttempt(
	ctx context.Context,
	attemptID int64,
	userID int64,
) (domain.Attempt, []domain.UserAnswer, []domain.GradedQuestion, error) {

	var attempt domain.Attempt
	var status string

	err := r.pool.QueryRow(ctx, `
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
		WHERE attempt_id = $1 AND user_id = $2
	`, attemptID, userID).Scan(
		&attempt.Id,
		&attempt.UserId,
		&attempt.QuizId,
		&status,
		&attempt.StartedAt,
		&attempt.FinishedAt,
		&attempt.EarnedPoints,
		&attempt.MaxPoints,
		&attempt.ScoredPercent,
	)

	if err != nil {
		return domain.Attempt{}, nil, nil,
			fmt.Errorf("get attempt: %w", err)
	}

	switch status {
	case "in-progress":
		attempt.Status = domain.AttemptStatusInProgress
	case "submitted":
		attempt.Status = domain.AttemptStatusSubmitted
	case "abandoned":
		attempt.Status = domain.AttemptStatusAbandoned
	default:
		return domain.Attempt{}, nil, nil,
			fmt.Errorf("unsupported attempt status: %s", status)
	}

	var answers []domain.UserAnswer
	var gradedQuestions []domain.GradedQuestion

	switch attempt.Status {

	case domain.AttemptStatusInProgress,
		domain.AttemptStatusAbandoned:

		rows, err := r.pool.Query(ctx, `
			SELECT question_id, COALESCE(text_answer, '')
			FROM zapiski.attempt_answers
			WHERE attempt_id = $1
			ORDER BY question_id
		`, attemptID)

		if err != nil {
			return domain.Attempt{}, nil, nil,
				fmt.Errorf("get user answers: %w", err)
		}

		for rows.Next() {
			var answer domain.UserAnswer

			if err := rows.Scan(
				&answer.QuestionID,
				&answer.TextAnswer,
			); err != nil {
				rows.Close()
				return domain.Attempt{}, nil, nil,
					fmt.Errorf("scan user answer: %w", err)
			}

			answers = append(answers, answer)
		}

		if err := rows.Err(); err != nil {
			rows.Close()
			return domain.Attempt{}, nil, nil,
				fmt.Errorf("iterate user answers: %w", err)
		}

		rows.Close()

		for i := range answers {
			optionRows, err := r.pool.Query(ctx, `
				SELECT option_id
				FROM zapiski.attempt_selected_options
				WHERE attempt_id = $1 AND question_id = $2
			`, attemptID, answers[i].QuestionID)

			if err != nil {
				return domain.Attempt{}, nil, nil,
					fmt.Errorf("get selected options: %w", err)
			}

			for optionRows.Next() {
				var optionID int64

				if err := optionRows.Scan(&optionID); err != nil {
					optionRows.Close()
					return domain.Attempt{}, nil, nil,
						fmt.Errorf("scan selected option: %w", err)
				}

				answers[i].SelectedOptionIDs = append(
					answers[i].SelectedOptionIDs,
					optionID,
				)
			}

			if err := optionRows.Err(); err != nil {
				optionRows.Close()
				return domain.Attempt{}, nil, nil,
					fmt.Errorf("iterate selected options: %w", err)
			}

			optionRows.Close()
		}

	case domain.AttemptStatusSubmitted:

		rows, err := r.pool.Query(ctx, `
			SELECT question_id, position, type::text, quest, points
			FROM zapiski.questions
			WHERE quiz_id = $1
			ORDER BY position
		`, attempt.QuizId)

		if err != nil {
			return domain.Attempt{}, nil, nil,
				fmt.Errorf("get questions: %w", err)
		}

		for rows.Next() {
			var question domain.GradedQuestion
			var questionType string

			if err := rows.Scan(
				&question.QuestionId,
				&question.Position,
				&questionType,
				&question.Quest,
				&question.MaxPoints,
			); err != nil {
				rows.Close()
				return domain.Attempt{}, nil, nil,
					fmt.Errorf("scan question: %w", err)
			}

			question.Type = domain.ParseQuestionType(questionType)

			if question.Type == domain.QuestionTypeUnspecified {
				rows.Close()
				return domain.Attempt{}, nil, nil,
					fmt.Errorf("unknown question type: %s", questionType)
			}

			gradedQuestions = append(gradedQuestions, question)
		}

		if err := rows.Err(); err != nil {
			rows.Close()
			return domain.Attempt{}, nil, nil,
				fmt.Errorf("iterate questions: %w", err)
		}

		rows.Close()

		for i := range gradedQuestions {
			question := &gradedQuestions[i]

			err := r.pool.QueryRow(ctx, `
				SELECT
					COALESCE(text_answer, ''),
					is_correct,
					points_awarded
				FROM zapiski.attempt_answers
				WHERE attempt_id = $1 AND question_id = $2
			`, attemptID, question.QuestionId).Scan(
				&question.TextAnswer,
				&question.IsCorrect,
				&question.PointsAwarded,
			)

			if err != nil {
				return domain.Attempt{}, nil, nil,
					fmt.Errorf("get question result: %w", err)
			}

			optionRows, err := r.pool.Query(ctx, `
				SELECT option_id, position, answer, is_correct
				FROM zapiski.options
				WHERE question_id = $1
				ORDER BY position
			`, question.QuestionId)

			if err != nil {
				return domain.Attempt{}, nil, nil,
					fmt.Errorf("get graded options: %w", err)
			}

			for optionRows.Next() {
				var option domain.GradedOption

				if err := optionRows.Scan(
					&option.OptionId,
					&option.Position,
					&option.Answer,
					&option.IsCorrect,
				); err != nil {
					optionRows.Close()
					return domain.Attempt{}, nil, nil,
						fmt.Errorf("scan graded option: %w", err)
				}

				question.GradedOptions = append(
					question.GradedOptions,
					option,
				)
			}

			if err := optionRows.Err(); err != nil {
				optionRows.Close()
				return domain.Attempt{}, nil, nil,
					fmt.Errorf("iterate graded options: %w", err)
			}

			optionRows.Close()

			selectedRows, err := r.pool.Query(ctx, `
				SELECT option_id
				FROM zapiski.attempt_selected_options
				WHERE attempt_id = $1 AND question_id = $2
			`, attemptID, question.QuestionId)

			if err != nil {
				return domain.Attempt{}, nil, nil,
					fmt.Errorf("get selected options: %w", err)
			}

			for selectedRows.Next() {
				var selectedOptionID int64

				if err := selectedRows.Scan(&selectedOptionID); err != nil {
					selectedRows.Close()
					return domain.Attempt{}, nil, nil,
						fmt.Errorf("scan selected option: %w", err)
				}

				for j := range question.GradedOptions {
					if question.GradedOptions[j].OptionId == selectedOptionID {
						question.GradedOptions[j].WasSelected = true
						break
					}
				}
			}

			if err := selectedRows.Err(); err != nil {
				selectedRows.Close()
				return domain.Attempt{}, nil, nil,
					fmt.Errorf("iterate selected options: %w", err)
			}

			selectedRows.Close()
		}
	}

	return attempt, answers, gradedQuestions, nil
}
