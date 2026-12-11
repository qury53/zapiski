package quiz

import (
	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

func toProtoQuiz(quiz domain.Quiz) *agentv1.Quiz {
	return &agentv1.Quiz{
		Id:            quiz.Id,
		Title:         quiz.Title,
		Source:        toProtoQuizSource(quiz.Source),
		Status:        toProtoQuizStatus(quiz.Status),
		Difficulty:    toProtoQuizDifficulty(quiz.Difficulty),
		QuestionCount: quiz.QuestionCount,
		Version:       quiz.Version,
		Questions:     toProtoQuestions(quiz.Questions),
	}
}

func toProtoQuestions(questions []domain.Question) []*agentv1.Question {
	result := make([]*agentv1.Question, 0, len(questions))

	for _, question := range questions {
		result = append(result, &agentv1.Question{
			QuestionId: question.Id,
			Position:   question.Position,
			Type:       toProtoQuestionType(question.Type),
			Quest:      question.Quest,
			Points:     question.Points,
			Options:    toProtoOptions(question.Options),
		})
	}

	return result
}

func toProtoOptions(options []domain.Option) []*agentv1.Option {
	result := make([]*agentv1.Option, 0, len(options))

	for _, option := range options {
		result = append(result, &agentv1.Option{
			OptionId: option.Id,
			Position: option.Position,
			Answer:   option.Answer,
		})
	}

	return result
}

func toProtoQuizSource(source domain.QuizSource) agentv1.QuizSource {
	switch source {
	case domain.QuizSourceNote:
		return agentv1.QuizSource_QUIZ_SOURCE_NOTE
	case domain.QuizSourceDocument:
		return agentv1.QuizSource_QUIZ_SOURCE_DOCUMENT
	case domain.QuizSourceManual:
		return agentv1.QuizSource_QUIZ_SOURCE_MANUAL
	default:
		return agentv1.QuizSource_QUIZ_SOURCE_UNSPECIFIED
	}
}

func toProtoQuizStatus(status domain.QuizStatus) agentv1.QuizStatus {
	switch status {
	case domain.QuizStatusPending:
		return agentv1.QuizStatus_QUIZ_STATUS_PENDING
	case domain.QuizStatusReady:
		return agentv1.QuizStatus_QUIZ_STATUS_READY
	case domain.QuizStatusFailed:
		return agentv1.QuizStatus_QUIZ_STATUS_FAILED
	default:
		return agentv1.QuizStatus_QUIZ_STATUS_UNSPECIFIED
	}
}

func toProtoQuizDifficulty(difficulty string) agentv1.QuizDifficulty {
	switch difficulty {
	case "easy":
		return agentv1.QuizDifficulty_QUIZ_DIFFICULTY_EASY
	case "medium":
		return agentv1.QuizDifficulty_QUIZ_DIFFICULTY_MEDIUM
	case "hard":
		return agentv1.QuizDifficulty_QUIZ_DIFFICULTY_HARD
	default:
		return agentv1.QuizDifficulty_QUIZ_DIFFICULTY_UNSPECIFIED
	}
}

func toProtoQuestionType(questionType string) agentv1.QuestionType {
	switch questionType {
	case "single-choice":
		return agentv1.QuestionType_QUESTION_TYPE_SINGLE_CHOICE
	case "multiple-choice":
		return agentv1.QuestionType_QUESTION_TYPE_MULTIPLE_CHOICE
	case "true-false":
		return agentv1.QuestionType_QUESTION_TYPE_TRUE_FALSE
	case "short-answer":
		return agentv1.QuestionType_QUESTION_TYPE_SHORT_ANSWER
	default:
		return agentv1.QuestionType_QUESTION_TYPE_UNSPECIFIED
	}
}
