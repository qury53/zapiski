package quiz

import (
	"time"

	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/api/internal/core/ports"
)

func fromProtoQuiz(quiz *agentv1.Quiz) ports.Quiz {
	if quiz == nil {
		return ports.Quiz{}
	}

	return ports.Quiz{
		ID:            quiz.GetId(),
		Title:         quiz.GetTitle(),
		Source:        quizSourceFromProto(quiz.GetSource()),
		Status:        quizStatusFromProto(quiz.GetStatus()),
		Difficulty:    quizDifficultyFromProto(quiz.GetDifficulty()),
		QuestionCount: quiz.GetQuestionCount(),
		Version:       quiz.GetVersion(),
		Questions:     fromProtoQuestions(quiz.GetQuestions()),
	}
}

func fromProtoQuestions(questions []*agentv1.Question) []ports.Question {
	result := make([]ports.Question, 0, len(questions))

	for _, question := range questions {
		if question == nil {
			continue
		}

		result = append(result, ports.Question{
			QuestionID: question.GetQuestionId(),
			Position:   question.GetPosition(),
			Type:       questionTypeFromProto(question.GetType()),
			Quest:      question.GetQuest(),
			Points:     question.GetPoints(),
			Options:    fromProtoOptions(question.GetOptions()),
		})
	}

	return result
}

func fromProtoOptions(options []*agentv1.Option) []ports.Option {
	result := make([]ports.Option, 0, len(options))

	for _, option := range options {
		if option == nil {
			continue
		}

		result = append(result, ports.Option{
			OptionID: option.GetOptionId(),
			Position: option.GetPosition(),
			Answer:   option.GetAnswer(),
		})
	}

	return result
}

func fromProtoAttempt(attempt *agentv1.Attempt) ports.Attempt {
	if attempt == nil {
		return ports.Attempt{}
	}

	var startedAt time.Time
	if attempt.GetStartedAt() != nil {
		startedAt = attempt.GetStartedAt().AsTime()
	}

	var finishedAt *time.Time
	if attempt.GetFinishedAt() != nil {
		value := attempt.GetFinishedAt().AsTime()
		finishedAt = &value
	}

	return ports.Attempt{
		AttemptID:     attempt.GetAttemptId(),
		QuizID:        attempt.GetQuizId(),
		Status:        attemptStatusFromProto(attempt.GetStatus()),
		StartedAt:     startedAt,
		FinishedAt:    finishedAt,
		EarnedPoints:  attempt.GetEarnedPoints(),
		MaxPoints:     attempt.GetMaxPoints(),
		ScoredPercent: attempt.GetScoredPercent(),
	}
}

func fromProtoAttempts(attempts []*agentv1.Attempt) []ports.Attempt {
	result := make([]ports.Attempt, 0, len(attempts))

	for _, attempt := range attempts {
		if attempt == nil {
			continue
		}

		result = append(result, fromProtoAttempt(attempt))
	}

	return result
}

func fromProtoGradedQuestions(questions []*agentv1.GradedQuestion) []ports.GradedQuestion {
	result := make([]ports.GradedQuestion, 0, len(questions))

	for _, question := range questions {
		if question == nil {
			continue
		}

		result = append(result, ports.GradedQuestion{
			QuestionID:    question.GetQuestionId(),
			Position:      question.GetPosition(),
			Quest:         question.GetQuest(),
			Type:          questionTypeFromProto(question.GetType()),
			TextAnswer:    question.GetTextAnswer(),
			Options:       fromProtoGradedOptions(question.GetOptions()),
			IsCorrect:     question.GetIsCorrect(),
			PointsAwarded: question.GetPointsAwarded(),
			MaxPoints:     question.GetMaxPoints(),
		})
	}

	return result
}

func fromProtoGradedOptions(options []*agentv1.GradedOption) []ports.GradedOption {
	result := make([]ports.GradedOption, 0, len(options))

	for _, option := range options {
		if option == nil {
			continue
		}

		result = append(result, ports.GradedOption{
			OptionID:    option.GetOptionId(),
			Position:    option.GetPosition(),
			Answer:      option.GetAnswer(),
			IsCorrect:   option.GetIsCorrect(),
			WasSelected: option.GetWasSelected(),
		})
	}

	return result
}

func fromProtoUserAnswers(answers []*agentv1.UserAnswer) []ports.UserAnswer {
	result := make([]ports.UserAnswer, 0, len(answers))

	for _, answer := range answers {
		if answer == nil {
			continue
		}

		selected := answer.GetSelectedOptionIds()
		if selected == nil {
			selected = []int64{}
		}

		result = append(result, ports.UserAnswer{
			QuestionID:        answer.GetQuestionId(),
			SelectedOptionIDs: selected,
			TextAnswer:        answer.GetTextAnswer(),
		})
	}

	return result
}

func quizSourceFromProto(source agentv1.QuizSource) ports.QuizSource {
	switch source {
	case agentv1.QuizSource_QUIZ_SOURCE_NOTE:
		return ports.QuizSourceNote
	case agentv1.QuizSource_QUIZ_SOURCE_DOCUMENT:
		return ports.QuizSourceDocument
	case agentv1.QuizSource_QUIZ_SOURCE_MANUAL:
		return ports.QuizSourceManual
	default:
		return ports.QuizSourceUnspecified
	}
}

func quizStatusFromProto(status agentv1.QuizStatus) ports.QuizStatus {
	switch status {
	case agentv1.QuizStatus_QUIZ_STATUS_PENDING:
		return ports.QuizStatusPending
	case agentv1.QuizStatus_QUIZ_STATUS_READY:
		return ports.QuizStatusReady
	case agentv1.QuizStatus_QUIZ_STATUS_FAILED:
		return ports.QuizStatusFailed
	default:
		return ports.QuizStatusUnspecified
	}
}

func quizDifficultyFromProto(difficulty agentv1.QuizDifficulty) ports.QuizDifficulty {
	switch difficulty {
	case agentv1.QuizDifficulty_QUIZ_DIFFICULTY_EASY:
		return ports.QuizDifficultyEasy
	case agentv1.QuizDifficulty_QUIZ_DIFFICULTY_MEDIUM:
		return ports.QuizDifficultyMedium
	case agentv1.QuizDifficulty_QUIZ_DIFFICULTY_HARD:
		return ports.QuizDifficultyHard
	default:
		return ports.QuizDifficultyUnspecified
	}
}

func questionTypeFromProto(questionType agentv1.QuestionType) ports.QuestionType {
	switch questionType {
	case agentv1.QuestionType_QUESTION_TYPE_SINGLE_CHOICE:
		return ports.QuestionTypeSingleChoice
	case agentv1.QuestionType_QUESTION_TYPE_MULTIPLE_CHOICE:
		return ports.QuestionTypeMultipleChoice
	case agentv1.QuestionType_QUESTION_TYPE_TRUE_FALSE:
		return ports.QuestionTypeTrueFalse
	case agentv1.QuestionType_QUESTION_TYPE_SHORT_ANSWER:
		return ports.QuestionTypeShortAnswer
	default:
		return ports.QuestionTypeUnspecified
	}
}

func attemptStatusFromProto(status agentv1.AttemptStatus) ports.AttemptStatus {
	switch status {
	case agentv1.AttemptStatus_ATTEMPT_STATUS_IN_PROGRESS:
		return ports.AttemptStatusInProgress
	case agentv1.AttemptStatus_ATTEMPT_STATUS_SUBMITTED:
		return ports.AttemptStatusSubmitted
	case agentv1.AttemptStatus_ATTEMPT_STATUS_ABANDONED:
		return ports.AttemptStatusAbandoned
	default:
		return ports.AttemptStatusUnspecified
	}
}
