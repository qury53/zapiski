package quiz

import (
	"context"
	"fmt"

	agent_metrics "github.com/qury53/GC_learn/agent/internal/core/metrics"
)

func (s *QuizService) SubmitAnswer(ctx context.Context, userID int64, attemptId int64, questionId int64, selectedOptions []int64, textAnswer string) (err error) {
	reason := agent_metrics.ReasonInternalError
	defer func() {
		if s.metrics == nil {
			return
		}

		if err == nil {
			s.metrics.QuizAnswerSuccess()
			return
		}

		s.metrics.QuizAnswerFailure(reason)
	}()

	err = s.repository.SubmitAnswer(ctx, userID, attemptId, questionId, selectedOptions, textAnswer)
	if err != nil {
		reason = agent_metrics.ReasonFromError(err)
		return fmt.Errorf("submit answers : %w", err)
	}
	return nil
}
