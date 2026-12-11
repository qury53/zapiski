package quiz

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (s *QuizService) StartAttempt(
	ctx context.Context,
	quizID int64,
	userID int64,
) (int64, error) {

	quiz, err := s.repository.GetQuiz(ctx, quizID, userID)
	if err != nil {
		return 0, fmt.Errorf("start attempt: get quiz: %w", err)
	}

	if quiz.Status != domain.QuizStatusReady {
		return 0, fmt.Errorf(
			"start attempt: quiz is not ready: %w",
			core_errors.ErrUnprocessableEntity,
		)
	}

	attemptID, err := s.repository.StartAttempt(
		ctx,
		domain.NewAttemptUninitialized(userID, quizID),
	)
	if err != nil {
		return 0, fmt.Errorf("start attempt: %w", err)
	}

	return attemptID, nil
}
