package quiz_transport

import (
	"context"
	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	"github.com/qury53/GC_learn/platform/logger"
)

type QuizTransport struct {
	agentv1.UnimplementedQuizServiceServer
	quizService QuizService
	log         *logger.Logger
}

type QuizService interface {
	CreateQuiz(
		ctx context.Context,
		userID int64,
		create_quiz domain.CreateQuiz,
	) (domain.QuizSummary, error)
}

func NewQuizTransport(
	quizService QuizService,
	log *logger.Logger,
) *QuizTransport {
	return &QuizTransport{
		quizService: quizService,
		log:         log,
	}
}
