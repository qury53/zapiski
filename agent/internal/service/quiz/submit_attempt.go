package quiz

import (
	"context"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

func (s *QuizService) SubmitAttempt(ctx context.Context, userID int64, attemptID int64) (domain.Attempt, []domain.GradedQuestion, error) {

	attempt, answersForGrade, err := s.GetAttemptForGrading(ctx, userID, attemptID)
	if err != nil {
		return domain.Attempt{}, []domain.GradedQuestion{}, err
	}

	attempt, gradedAnswers, err := s.gradeAttempt(attempt, answersForGrade)
	if err != nil {
		return domain.Attempt{}, []domain.GradedQuestion{}, err
	}

	return attempt, gradedAnswers, nil

}
