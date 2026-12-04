package quiz_service

import (
	"context"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	"github.com/qury53/GC_learn/agent/internal/core/pkg/ai_provider"
	"github.com/qury53/GC_learn/platform/logger"
)

type QuizService struct {
	quizRepository QuizRepository
	noteGetter     NoteGetter
	documentGetter DocumentGetter
	aiProvider     ai_provider.AIProvider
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

type NoteGetter interface {
	GetNote(ctx context.Context, id int64, userID int64) (domain.Note, error)
}

type DocumentGetter interface {
	GetDocument(ctx context.Context, id int64) (domain.Document, error)
}

func NewQuizService(
	quizRepository QuizRepository,
	aiProvider ai_provider.AIProvider,
	log *logger.Logger,
) *QuizService {
	return &QuizService{
		quizRepository: quizRepository,
		aiProvider:     aiProvider,
		log:            log,
	}
}
