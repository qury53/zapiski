package quiz

import "github.com/qury53/GC_learn/agent/internal/core/domain"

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
