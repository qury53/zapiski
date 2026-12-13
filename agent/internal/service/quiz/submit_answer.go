package quiz

import (
	"context"
	"fmt"
)

func (s *QuizService) SubmitAnswer(ctx context.Context, userID int64, attemptId int64, questionId int64, selectedOptions []int64, textAnswer string) error {

	err := s.repository.SubmitAnswer(ctx, userID, attemptId, questionId, selectedOptions, textAnswer)
	if err != nil {
		return fmt.Errorf("submit answers : %w", err)
	}
	return nil
}
