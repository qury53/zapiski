package quiz_repository

import (
	"time"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

const quizColumns = `
	id,
	title,
	status::text AS status,
	difficulty::text AS difficulty,
	source::text AS source,
	note_id,
	document_id,
	question_count,
	error,
	created_at,
	updated_at
`

type QuizModel struct {
	ID            int64
	Title         string
	Status        string
	Difficulty    string
	Source        string
	NoteID        *int64
	DocumentID    *int64
	QuestionCount int32
	Error         *string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func modelToDomain(model QuizModel) domain.QuizSummary {
	return domain.QuizSummary{
		ID:            model.ID,
		Title:         model.Title,
		Status:        statusToDomain(model.Status),
		Difficulty:    difficultyToDomain(model.Difficulty),
		Source:        sourceToDomain(model.Source),
		NoteID:        model.NoteID,
		DocumentID:    model.DocumentID,
		QuestionCount: model.QuestionCount,
		Error:         model.Error,
		CreatedAt:     model.CreatedAt,
		UpdatedAt:     model.UpdatedAt,
	}
}

func statusToDomain(status string) domain.QuizStatus {
	switch status {
	case "pending":
		return domain.QuizStatusPending
	case "ready":
		return domain.QuizStatusReady
	case "failed":
		return domain.QuizStatusFailed
	default:
		return domain.QuizStatusUnspicified
	}
}

func difficultyToDomain(difficulty string) domain.QuizDifficulty {
	switch difficulty {
	case "easy":
		return domain.QuizDifficultyEasy
	case "medium":
		return domain.QuizDifficutyMedium
	case "hard":
		return domain.QuizDifficultyHard
	default:
		return domain.QuizDifficultyUnspecified
	}
}

func difficultyToModel(difficulty domain.QuizDifficulty) string {
	switch difficulty {
	case domain.QuizDifficultyEasy:
		return "easy"
	case domain.QuizDifficultyHard:
		return "hard"
	default:
		return "medium"
	}
}

func sourceToDomain(source string) domain.QuizSource {
	switch source {
	case "note":
		return domain.QuizSourceNote
	case "document":
		return domain.QuizSourceDocument
	default:
		return domain.QuizSourceUnspecified
	}
}
