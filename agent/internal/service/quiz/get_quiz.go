package quiz

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (s *QuizService) GetQuiz(ctx context.Context, quizID int64, userID int64) (domain.Quiz, error) {
	if quizID <= 0 {
		return domain.Quiz{}, fmt.Errorf("get quiz: quiz id is required: %w", core_errors.ErrInvalidArgument)
	}

	if userID <= 0 {
		return domain.Quiz{}, fmt.Errorf("get quiz: user id is required: %w", core_errors.ErrUnauthorized)
	}

	quiz, err := s.repository.GetQuiz(ctx, quizID, userID)
	if err != nil {
		return domain.Quiz{}, fmt.Errorf("get quiz: %w", err)
	}

	return quiz, nil
}
