package quiz

import (
	"context"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

func (s *QuizService) GetAttemptForGrading(ctx context.Context, userID int64, attemptId int64) (domain.Attempt, []domain.QuestionForGrading, error) {

	attempt, graded, err := s.GetAttemptForGrading(ctx, userID, attemptId)
	if err != nil {
		return domain.Attempt{}, []domain.QuestionForGrading{}, err
	}
	return attempt, graded, nil
}
