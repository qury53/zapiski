package quiz

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (s *QuizService) SubmitAttempt(
	ctx context.Context,
	userID int64,
	attemptID int64,
) (domain.Attempt, []domain.GradedQuestion, error) {
	if userID <= 0 || attemptID <= 0 {
		return domain.Attempt{}, nil, fmt.Errorf(
			"submit attempt: invalid identifiers: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	attempt, answersForGrade, err := s.GetAttemptForGrading(ctx, userID, attemptID)
	if err != nil {
		return domain.Attempt{}, nil, err
	}

	attempt, gradedAnswers, err := s.gradeAttempt(attempt, answersForGrade)
	if err != nil {
		return domain.Attempt{}, nil, err
	}

	if err := s.repository.SaveGradedAttempt(ctx, attempt, gradedAnswers); err != nil {
		return domain.Attempt{}, nil, err
	}

	return attempt, gradedAnswers, nil
}
