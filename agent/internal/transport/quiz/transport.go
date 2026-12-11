package quiz

import (
	"context"
	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	"github.com/qury53/GC_learn/platform/logger"
)

type QuizTransport struct {
	agentv1.UnimplementedQuizServiceServer
	service QuizService
	log     *logger.Logger
}

type QuizService interface {
	GenerateQuiz(ctx context.Context, userID int64, source domain.QuizSource, refID int64, model string, chatMode int) (domain.Quiz, error)
	GetQuiz(ctx context.Context, quizID int64, userID int64) (domain.Quiz, error)
	StartAttempt(ctx context.Context, quizID int64, userID int64) (int64, error)
}

func NewQuizTransport(service QuizService, log *logger.Logger) *QuizTransport {
	return &QuizTransport{
		service: service,
		log:     log,
	}
}
