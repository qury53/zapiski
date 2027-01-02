package quiz

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	agent_metrics "github.com/qury53/GC_learn/agent/internal/core/metrics"
)

func (s *QuizService) SubmitAttempt(
	ctx context.Context,
	userID int64,
	attemptID int64,
) (attempt domain.Attempt, gradedAnswers []domain.GradedQuestion, err error) {
	reason := agent_metrics.ReasonInternalError
	defer func() {
		if s.metrics == nil {
			return
		}

		if err == nil {
			score := 0.0
			if attempt.ScoredPercent != nil {
				score = *attempt.ScoredPercent
			}
			s.metrics.QuizAttemptSubmittedSuccess(score)
			return
		}

		s.metrics.QuizAttemptSubmittedFailure(reason)
	}()

	if userID <= 0 || attemptID <= 0 {
		reason = agent_metrics.ReasonInvalidInput
		return domain.Attempt{}, nil, fmt.Errorf(
			"submit attempt: invalid identifiers: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	attempt, answersForGrade, err := s.GetAttemptForGrading(ctx, userID, attemptID)
	if err != nil {
		reason = agent_metrics.ReasonFromError(err)
		return domain.Attempt{}, nil, err
	}

	attempt, gradedAnswers, err = s.gradeAttempt(attempt, answersForGrade)
	if err != nil {
		reason = agent_metrics.ReasonInternalError
		return domain.Attempt{}, nil, err
	}

	if err := s.repository.SaveGradedAttempt(ctx, attempt, gradedAnswers); err != nil {
		reason = agent_metrics.ReasonFromError(err)
		return domain.Attempt{}, nil, err
	}

	return attempt, gradedAnswers, nil
}
