package quiz

import "github.com/qury53/GC_learn/agent/internal/core/domain"

type QuizModel struct {
	ID            int64
	Version       int64
	UserID        int64
	NoteID        *int64
	DocumentID    *int64
	Source        string
	Status        string
	Title         string
	Difficulty    string
	QuestionCount int32
}

func modelToDomain(model QuizModel) domain.Quiz {
	return domain.Quiz{
		Id:            model.ID,
		Version:       model.Version,
		UserId:        model.UserID,
		NoteId:        model.NoteID,
		DocumentId:    model.DocumentID,
		Source:        modelSourceToDomain(model.Source),
		Status:        domain.ParseQuizStatus(model.Status),
		Title:         model.Title,
		Difficulty:    model.Difficulty,
		QuestionCount: model.QuestionCount,
	}
}

func modelSourceToDomain(source string) domain.QuizSource {
	switch source {
	case "note":
		return domain.QuizSourceNote
	case "document":
		return domain.QuizSourceDocument
	case "manual":
		return domain.QuizSourceManual
	default:
		return domain.QuizSourceUnspecified
	}
}

func questionTypeToModel(questionType string) string {
	switch questionType {
	case "single-choice", "multiple-choice", "true-false", "short-answer":
		return questionType
	default:
		return "unspecified"
	}
}

func sourceToModel(source domain.QuizSource) string {
	switch source {
	case domain.QuizSourceNote:
		return "note"
	case domain.QuizSourceDocument:
		return "document"
	default:
		return "manual"
	}
}
