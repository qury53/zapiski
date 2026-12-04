package quiz_service

import (
	"context"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	"github.com/qury53/GC_learn/platform/logger"
)

type QuizService struct {
	quizRepository QuizRepository
	log            *logger.Logger
}

type QuizRepository interface {
	CreateQuiz(
		ctx context.Context,
		create_quiz domain.CreateQuiz,
	) (domain.QuizSummary, error)

	CreateQuestions(
		ctx context.Context,
		question domain.Question,
	) (domain.Question, error)
}
