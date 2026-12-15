package quiz

import (
	"context"

	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/logger"
)

type QuizService interface {
	GenerateQuiz(ctx context.Context, req ports.GenerateQuizRequest) (ports.Quiz, error)
	GetQuiz(ctx context.Context, quizID int64) (ports.Quiz, error)
	StartAttempt(ctx context.Context, quizID int64) (int64, error)
	SubmitAnswer(
		ctx context.Context,
		attemptID int64,
		questionID int64,
		selectedOptionIDs []int64,
		textAnswer string,
	) error
	SubmitAttempt(ctx context.Context, attemptID int64) (ports.Attempt, []ports.GradedQuestion, error)
	GetAttempt(ctx context.Context, attemptID int64) (ports.Attempt, []ports.UserAnswer, []ports.GradedQuestion, error)
	ListUserAttempts(ctx context.Context, userID int64, limit int32, offset int32) ([]ports.Attempt, error)
}

type QuizTransport struct {
	service QuizService
	log     *logger.Logger
}

func NewQuizTransport(
	service QuizService,
	log *logger.Logger,
) *QuizTransport {
	return &QuizTransport{
		service: service,
		log:     log,
	}
}
