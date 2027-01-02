package quiz

import (
	"context"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	agent_metrics "github.com/qury53/GC_learn/agent/internal/core/metrics"
	"github.com/qury53/GC_learn/agent/internal/core/pkg/ai_provider"
	"github.com/qury53/GC_learn/platform/logger"
)

type QuizService struct {
	log        *logger.Logger
	metrics    *agent_metrics.Metrics
	repository QuizRepository
	ai         ai_provider.AIProvider
	note       NoteProvider
	document   DocumentProvider
}

type NoteProvider interface {
	GetNote(ctx context.Context, id int64, userID int64) (domain.Note, error)
}

type DocumentProvider interface {
	GetDocument(ctx context.Context, id int64, userID int64) (domain.Document, error)
}

type QuizRepository interface {
	GenerateQuiz(ctx context.Context, quiz domain.Quiz) (domain.Quiz, error)
	GetQuiz(ctx context.Context, quizID int64, userID int64) (domain.Quiz, error)
	StartAttempt(ctx context.Context, attempt domain.Attempt) (int64, error)
	SubmitAnswer(ctx context.Context, userID int64, attemptId int64, questionId int64, selectedOptions []int64, textAnswer string) error
	GetAttemptForGrading(ctx context.Context, userID int64, attemptID int64) (domain.Attempt, []domain.QuestionForGrading, error)
	SaveGradedAttempt(ctx context.Context, attempt domain.Attempt, questions []domain.GradedQuestion) error
	GetAttempt(ctx context.Context, attemptID int64, userId int64) (domain.Attempt, []domain.UserAnswer, []domain.GradedQuestion, error)
	ListAttemptsUser(ctx context.Context, userId int64, limit int32, offset int32) ([]domain.Attempt, error)
}

func NewQuizService(
	log *logger.Logger,
	repository QuizRepository,
	ai ai_provider.AIProvider,
	note NoteProvider,
	document DocumentProvider,
	metrics *agent_metrics.Metrics,
) *QuizService {
	return &QuizService{
		log:        log,
		metrics:    metrics,
		repository: repository,
		ai:         ai,
		note:       note,
		document:   document,
	}
}
