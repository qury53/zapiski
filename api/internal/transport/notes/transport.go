package notes

import (
	"context"

	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/logger"
)

type NoteService interface {
	CreateNote(ctx context.Context, req ports.CreateNoteRequest) (ports.Note, error)
	SaveNoteFromMessage(ctx context.Context, req ports.SaveNoteFromMessageRequest) (ports.Note, error)
	GetNote(ctx context.Context, id int64) (ports.Note, error)
	ListNotes(ctx context.Context, req ports.ListNotesRequest) (ports.ListNotesResponse, error)
	UpdateNote(ctx context.Context, id int64, req ports.UpdateNoteRequest) (ports.Note, error)
	DeleteNote(ctx context.Context, id int64, version *int64) error
}

type NoteTransport struct {
	service NoteService
	log     *logger.Logger
}

func NewNoteTransport(service NoteService, log *logger.Logger) *NoteTransport {
	return &NoteTransport{service: service, log: log}
}
