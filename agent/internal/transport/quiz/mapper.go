package quiz_transport

import (
	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func ToDomainQuestionTypes(
	types []agentv1.QuestionType,
) []domain.QuestionType {
	domainTypes := make([]domain.QuestionType, len(types))

	for i := range types {
		domainTypes = append(domainTypes, domain.QuestionType(i))
	}

	return domainTypes
}

func ToDomainSettings(settings *agentv1.QuizSettings) domain.QuizSettings {
	return domain.QuizSettings{
		Title:         settings.GetTitle(),
		Difficulty:    domain.QuizDifficulty(settings.Difficulty),
		QuestionCount: settings.GetQuestionCount(),
		Additions:     settings.Additions,
		QuestionTypes: ToDomainQuestionTypes(settings.QuestionTypes),
	}
}

func ToDomainCreateQuiz(
	req *agentv1.CreateQuizRequest,
) domain.CreateQuiz {
	return domain.CreateQuiz{
		Source:   domain.QuizSource(req.GetSource()),
		SourceID: req.GetSourceId(),
		Settings: ToDomainSettings(req.Settings),
	}
}

func ToProtoCreateQuizResponse(
	summary domain.QuizSummary,
) *agentv1.CreateQuizResponse {
	return &agentv1.CreateQuizResponse{
		Quiz: ToProtoQuizSummary(summary),
	}
}

func ToProtoQuizSummary(
	summary domain.QuizSummary,
) *agentv1.QuizSummary {
	return &agentv1.QuizSummary{
		Id:            summary.ID,
		Title:         summary.Title,
		Status:        agentv1.QuizStatus(summary.Status),
		Difficulty:    agentv1.QuizDifficulty(summary.Difficulty),
		Source:        agentv1.QuizSource(summary.Source),
		NoteId:        summary.NoteID,
		DocumentId:    summary.DocumentID,
		QuestionCount: summary.QuestionCount,
		Error:         summary.Error,
		CreatedAt:     timestamppb.New(summary.CreatedAt),
		UpdatedAt:     timestamppb.New(summary.UpdatedAt),
	}
}
