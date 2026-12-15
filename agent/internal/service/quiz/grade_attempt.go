package quiz

import (
	"fmt"
	"time"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

func (s *QuizService) gradeAttempt(
	attempt domain.Attempt,
	questions []domain.QuestionForGrading,
) (domain.Attempt, []domain.GradedQuestion, error) {

	var gradedQuestions []domain.GradedQuestion

	var earnedPoints int32
	var maxPoints int32

	for i := range questions {
		question := questions[i]

		questionType := domain.ParseQuestionType(question.Type)

		if questionType == domain.QuestionTypeUnspecified {
			return domain.Attempt{}, nil,
				fmt.Errorf("unknown question type: %s", question.Type)
		}

		gradedQuestion := domain.GradedQuestion{
			QuestionId: question.QuestionID,
			Position:   question.Position,
			Quest:      question.Quest,
			Type:       questionType,
			TextAnswer: question.TextAnswer,
			MaxPoints:  question.MaxPoints,
		}

		if questionType == domain.QuestionTypeShortAnswer {
			// Генератор пока не создаёт short-answer с эталонным ответом,
			// поэтому такой вопрос не может быть засчитан автоматически.
			maxPoints += question.MaxPoints
			gradedQuestions = append(gradedQuestions, gradedQuestion)

			continue
		}

		var correctCount int
		var selectedCount int
		var correctSelectedCount int

		for j := range question.Options {
			option := question.Options[j]

			if option.IsCorrect {
				correctCount++
			}

			if option.WasSelected {
				selectedCount++

				if option.IsCorrect {
					correctSelectedCount++
				}
			}

			gradedOption := domain.GradedOption{
				OptionId:    option.OptionID,
				Position:    option.Position,
				Answer:      option.Answer,
				IsCorrect:   option.IsCorrect,
				WasSelected: option.WasSelected,
			}

			gradedQuestion.GradedOptions = append(
				gradedQuestion.GradedOptions,
				gradedOption,
			)
		}

		gradedQuestion.IsCorrect = correctCount > 0 &&
			correctCount == selectedCount &&
			correctSelectedCount == correctCount

		if gradedQuestion.IsCorrect {
			gradedQuestion.PointsAwarded = question.MaxPoints
		}

		earnedPoints += gradedQuestion.PointsAwarded
		maxPoints += gradedQuestion.MaxPoints

		gradedQuestions = append(
			gradedQuestions,
			gradedQuestion,
		)
	}

	if maxPoints == 0 {
		return domain.Attempt{}, nil,
			fmt.Errorf("cannot grade quiz without questions")
	}

	scoredPercent := float64(earnedPoints) /
		float64(maxPoints) * 100

	finishedAt := time.Now()
	attempt.EarnedPoints = &earnedPoints
	attempt.MaxPoints = &maxPoints
	attempt.ScoredPercent = &scoredPercent
	attempt.Status = domain.AttemptStatusSubmitted
	attempt.FinishedAt = &finishedAt

	return attempt, gradedQuestions, nil
}
