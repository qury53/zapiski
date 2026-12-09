package quiz_repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (r *QuizRepository) CreateQuiz(
	ctx context.Context,
	createQuiz domain.CreateQuiz,
) (domain.QuizSummary, error) {
	if createQuiz.UserID <= 0 {
		return domain.QuizSummary{}, fmt.Errorf(
			"create quiz: userID must be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if createQuiz.SourceID <= 0 {
		return domain.QuizSummary{}, fmt.Errorf(
			"create quiz: sourceID must be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	difficulty := difficultyToModel(createQuiz.Settings.Difficulty)
	title := strings.TrimSpace(createQuiz.Settings.Title)

	var query string

	switch createQuiz.Source {
	case domain.QuizSourceNote:
		// INSERT ... SELECT проверяет владельца источника в SQL:
		// чужой/удалённый конспект не создаст квиз.
		query = `
			INSERT INTO zapiski.quizzes (
				user_id,
				source,
				note_id,
				document_id,
				title,
				difficulty,
				additions,
				question_count,
				status
			)
			SELECT
				$1::bigint,
				'note'::zapiski.quiz_source,
				n.id,
				NULL,
				COALESCE(NULLIF($2::text, ''), n.title),
				$3::zapiski.quiz_difficulty,
				$4::text,
				GREATEST($6::int, 0),
				'pending'::zapiski.quiz_status
			FROM zapiski.notes n
			WHERE n.id = $5::bigint
				AND n.user_id = $1::bigint
				AND n.deleted_at IS NULL
			RETURNING ` + quizColumns

	case domain.QuizSourceDocument:
		query = `
			INSERT INTO zapiski.quizzes (
				user_id,
				source,
				note_id,
				document_id,
				title,
				difficulty,
				additions,
				question_count,
				status
			)
			SELECT
				$1::bigint,
				'document'::zapiski.quiz_source,
				NULL,
				d.id,
				COALESCE(NULLIF($2::text, ''), d.filename),
				$3::zapiski.quiz_difficulty,
				$4::text,
				GREATEST($6::int, 0),
				'pending'::zapiski.quiz_status
			FROM zapiski.documents d
			WHERE d.id = $5::bigint
				AND d.user_id = $1::bigint
				AND d.deleted_at IS NULL
			RETURNING ` + quizColumns

	default:
		return domain.QuizSummary{}, fmt.Errorf(
			"create quiz: unknown source %d: %w",
			createQuiz.Source,
			core_errors.ErrInvalidArgument,
		)
	}

	var model QuizModel

	err := r.pool.QueryRow(
		ctx,
		query,
		createQuiz.UserID,
		title,
		difficulty,
		createQuiz.Settings.Additions,
		createQuiz.SourceID,
		createQuiz.Settings.QuestionCount,
	).Scan(
		&model.ID,
		&model.Title,
		&model.Status,
		&model.Difficulty,
		&model.Source,
		&model.NoteID,
		&model.DocumentID,
		&model.QuestionCount,
		&model.Error,
		&model.CreatedAt,
		&model.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.QuizSummary{}, fmt.Errorf(
				"create quiz: source not found: %w",
				core_errors.ErrNotFound,
			)
		}

		return domain.QuizSummary{}, fmt.Errorf("create quiz: %w", err)
	}

	return modelToDomain(model), nil
}
