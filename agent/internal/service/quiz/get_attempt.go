package quiz

import (
	"context"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

func (s *QuizService) GetAttempt(ctx context.Context, attemptID int64, userID int64) (domain.Attempt, []domain.UserAnswer, []domain.GradedQuestion, error) {

	attempt, answers, questions, err := s.repository.GetAttempt(ctx, attemptID, userID)
	if err != nil {
		return domain.Attempt{}, nil, nil, err
	}

	return attempt, answers, questions, nil
}
