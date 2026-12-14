package quiz

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

func (s *QuizService) ListAttemptsUser(ctx context.Context, userId int64, limit int32, offset int32) ([]domain.Attempt, error) {

	attempts, err := s.repository.ListAttemptsUser(ctx, userId, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get all user's attempts: %w", err)
	}
	return attempts, nil
}
