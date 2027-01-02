package quiz

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	agent_metrics "github.com/qury53/GC_learn/agent/internal/core/metrics"
)

func (s *QuizService) StartAttempt(
	ctx context.Context,
	quizID int64,
	userID int64,
) (attemptID int64, err error) {
	reason := agent_metrics.ReasonInternalError
	defer func() {
		if s.metrics == nil {
			return
		}

		if err == nil {
			s.metrics.QuizAttemptStartedSuccess()
			return
		}

		s.metrics.QuizAttemptStartedFailure(reason)
	}()

	quiz, err := s.repository.GetQuiz(ctx, quizID, userID)
	if err != nil {
		reason = agent_metrics.ReasonFromError(err)
		return 0, fmt.Errorf("start attempt: get quiz: %w", err)
	}

	if quiz.Status != domain.QuizStatusReady {
		reason = agent_metrics.ReasonUnprocessable
		return 0, fmt.Errorf(
			"start attempt: quiz is not ready: %w",
			core_errors.ErrUnprocessableEntity,
		)
	}

	attemptID, err = s.repository.StartAttempt(
		ctx,
		domain.NewAttemptUninitialized(userID, quizID),
	)
	if err != nil {
		reason = agent_metrics.ReasonFromError(err)
		return 0, fmt.Errorf("start attempt: %w", err)
	}

	return attemptID, nil
}
