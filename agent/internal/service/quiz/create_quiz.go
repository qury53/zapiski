package quiz_service

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

func (s *QuizService) CreateQuiz(
	ctx context.Context,
	userID int64,
	create_quiz domain.CreateQuiz,
) (domain.QuizSummary, error) {
	//1. создать summary
	create_quiz.UserID = userID

	summary, err := s.quizRepository.CreateQuiz(ctx, create_quiz)
	if err != nil {
		return domain.QuizSummary{}, fmt.Errorf(
			"CreateQuiz service: %w",
			err,
		)
	}

	//2. хуйнуть горутины для параллельного создания
	go s.generateQuestions(ctx, userID, summary)
	//3. вернуть summary
	return summary, nil
}
