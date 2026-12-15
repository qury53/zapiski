package quiz

import (
	"context"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

func (s *QuizService) GetAttemptForGrading(
	ctx context.Context,
	userID int64,
	attemptID int64,
) (domain.Attempt, []domain.QuestionForGrading, error) {
	return s.repository.GetAttemptForGrading(ctx, userID, attemptID)
}
