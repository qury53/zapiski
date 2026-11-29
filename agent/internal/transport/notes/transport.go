package notes_transport

import (
	"context"
	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	"github.com/qury53/GC_learn/platform/logger"
)

type NoteTransport struct {
	agentv1.UnimplementedNoteServiceServer
	log         *logger.Logger
	noteService NoteService
}

type NoteService interface {
	CreateNote(ctx context.Context, note domain.Note) (domain.Note, error)

	SaveNoteFromMessage(
		ctx context.Context,
		userID int64,
		title string,
		msgID int64,
	) (domain.Note, error)

	GetNote(ctx context.Context, id int64, userID int64) (domain.Note, error)

	ListNotes(
		ctx context.Context,
		userID int64,
		limit *int,
		offset *int,
		source domain.NoteSource,
		chatID *int64,
	) ([]domain.Note, int64, error)

	UpdateNote(
		ctx context.Context,
		notePatch domain.NotePatch,
	) (domain.Note, error)

	DeleteNote(
		ctx context.Context,
		id int64,
		userID int64,
		version *int64,
	) error
}

func NewNoteTransport(
	service NoteService,
	log *logger.Logger,
) *NoteTransport {
	return &NoteTransport{
		noteService: service,
		log:         log,
	}
}
