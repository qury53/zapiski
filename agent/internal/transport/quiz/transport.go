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
	GenerateQuiz(ctx context.Context, userID int64, source domain.QuizSource, refID int64, questionCount int32, model domain.ChatModel, chatMode int) (domain.Quiz, error)
	GetQuiz(ctx context.Context, quizID int64, userID int64) (domain.Quiz, error)
	StartAttempt(ctx context.Context, quizID int64, userID int64) (int64, error)
	SubmitAnswer(ctx context.Context, userID int64, attemptId int64, questionId int64, selectedOptions []int64, textAnswer string) error
	SubmitAttempt(ctx context.Context, userID int64, attemptID int64) (domain.Attempt, []domain.GradedQuestion, error)
	GetAttempt(ctx context.Context, attemptID int64, userId int64) (domain.Attempt, []domain.UserAnswer, []domain.GradedQuestion, error)
	ListAttemptsUser(ctx context.Context, userId int64, limit int32, offset int32) ([]domain.Attempt, error)
}

func NewQuizTransport(service QuizService, log *logger.Logger) *QuizTransport {
	return &QuizTransport{
		service: service,
		log:     log,
	}
}
