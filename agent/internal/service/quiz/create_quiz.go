package quiz_service

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

func (s *QuizService) CreateQuiz(
	ctx context.Context,
	create_quiz domain.CreateQuiz,
) (domain.QuizSummary, error) {
	//1. создать summary
	summary, err := s.quizRepository.CreateQuiz(ctx, create_quiz)
	if err != nil {
		return domain.QuizSummary{}, fmt.Errorf(
			"CreateQuiz service: %w",
			err,
		)
	}

	//2. хуйнуть горутины для параллельного создания
	go s.generateQuestions(ctx, summary)
	//3. вернуть summary
	return summary, nil
}
