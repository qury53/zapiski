package quiz

import (
	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	"google.golang.org/protobuf/types/known/timestamppb"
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

func toProtoAttempt(attempt domain.Attempt) *agentv1.Attempt {
	result := &agentv1.Attempt{
		AttemptId: attempt.Id,
		QuizId:    attempt.QuizId,
		Status:    toProtoAttemptStatus(attempt.Status),
		StartedAt: timestamppb.New(attempt.StartedAt),
	}

	if attempt.FinishedAt != nil {
		result.FinishedAt = timestamppb.New(*attempt.FinishedAt)
	}

	if attempt.EarnedPoints != nil {
		result.EarnedPoints = *attempt.EarnedPoints
	}

	if attempt.MaxPoints != nil {
		result.MaxPoints = *attempt.MaxPoints
	}

	if attempt.ScoredPercent != nil {
		result.ScoredPercent = *attempt.ScoredPercent
	}

	return result
}

func toProtoAttemptStatus(status domain.AttemptStatus) agentv1.AttemptStatus {
	switch status {
	case domain.AttemptStatusInProgress:
		return agentv1.AttemptStatus_ATTEMPT_STATUS_IN_PROGRESS
	case domain.AttemptStatusSubmitted:
		return agentv1.AttemptStatus_ATTEMPT_STATUS_SUBMITTED
	case domain.AttemptStatusAbandoned:
		return agentv1.AttemptStatus_ATTEMPT_STATUS_ABANDONED
	default:
		return agentv1.AttemptStatus_ATTEMPT_STATUS_UNSPECIFIED
	}
}
func toProtoGradedQuestions(questions []domain.GradedQuestion) []*agentv1.GradedQuestion {
	result := make([]*agentv1.GradedQuestion, 0, len(questions))

	for i := range questions {
		result = append(result, toProtoGradedQuestion(questions[i]))
	}

	return result
}

func toProtoListAttempts(attempts []domain.Attempt) []*agentv1.Attempt {
	result := make([]*agentv1.Attempt, 0, len(attempts))

	for i := range attempts {
		result = append(result, toProtoAttempt(attempts[i]))
	}

	return result
}

func toProtoGradedQuestion(question domain.GradedQuestion) *agentv1.GradedQuestion {
	return &agentv1.GradedQuestion{
		QuestionId:    question.QuestionId,
		Position:      question.Position,
		Quest:         question.Quest,
		Type:          toProtoQuestionType(domain.ParseQuestionTypeToString(question.Type)),
		TextAnswer:    question.TextAnswer,
		Options:       toProtoGradedOptions(question.GradedOptions),
		IsCorrect:     question.IsCorrect,
		PointsAwarded: question.PointsAwarded,
		MaxPoints:     question.MaxPoints,
	}
}

func toProtoGradedOptions(options []domain.GradedOption) []*agentv1.GradedOption {
	result := make([]*agentv1.GradedOption, 0, len(options))

	for i := range options {
		option := options[i]

		result = append(result, &agentv1.GradedOption{
			OptionId:    option.OptionId,
			Position:    option.Position,
			Answer:      option.Answer,
			IsCorrect:   option.IsCorrect,
			WasSelected: option.WasSelected,
		})
	}

	return result
}

func toProtoUserAnswers(answers []domain.UserAnswer) []*agentv1.UserAnswer {
	result := make([]*agentv1.UserAnswer, 0, len(answers))

	for i := range answers {
		result = append(result, &agentv1.UserAnswer{
			QuestionId:        answers[i].QuestionID,
			SelectedOptionIds: answers[i].SelectedOptionIDs,
			TextAnswer:        answers[i].TextAnswer,
		})
	}

	return result
}
