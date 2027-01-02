package notes_service

import (
	"context"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	agent_metrics "github.com/qury53/GC_learn/agent/internal/core/metrics"
	"github.com/qury53/GC_learn/platform/logger"
)

type NoteService struct {
	log               *logger.Logger
	metrics           *agent_metrics.Metrics
	noteRepository    NoteRepository
	chatRepository    ChatRepository
	messageRepository MessageRepository
}

type MessageRepository interface {
	GetMessage(ctx context.Context, msgID int64) (domain.Message, error)
}

type ChatRepository interface {
	GetChat(
		ctx context.Context,
		chatID int,
	) (domain.Chat, error)
}

type NoteRepository interface {
	CreateNote(ctx context.Context, note domain.Note) (domain.Note, error)
	GetNote(ctx context.Context, id int64, userID int64) (domain.Note, error)
	ListNotes(
		ctx context.Context,
		userID int64,
		limit int,
		offset int,
		source *domain.NoteSource,
		chatID *int64,
	) ([]domain.Note, int64, error)
	UpdateNote(ctx context.Context, patch domain.NotePatch) (domain.Note, error)
	DeleteNote(ctx context.Context, id int64, userID int64, version *int64) error
}

func NewNoteService(
	log *logger.Logger,
	noteRepository NoteRepository,
	chatRepository ChatRepository,
	messageRepository MessageRepository,
	metrics *agent_metrics.Metrics,
) *NoteService {
	return &NoteService{
		log:               log,
		metrics:           metrics,
		noteRepository:    noteRepository,
		chatRepository:    chatRepository,
		messageRepository: messageRepository,
	}
}
