package notes

import (
	"context"
	"fmt"
	"strings"

	core_errors "github.com/qury53/GC_learn/api/internal/core/errors"
	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/logger"
	"github.com/qury53/GC_learn/platform/tracing"
)

type NoteService struct {
	client ports.NoteClient
	log    *logger.Logger
}

func NewNoteService(client ports.NoteClient, log *logger.Logger) *NoteService {
	return &NoteService{client: client, log: log}
}

func (s *NoteService) CreateNote(ctx context.Context, req ports.CreateNoteRequest) (ports.Note, error) {
	ctx, span := tracing.StartSpan(ctx, "notes.create_note")
	defer span.End()

	if err := validateContent(req.Title, req.Content); err != nil {
		return ports.Note{}, err
	}
	if req.ChatID != nil && *req.ChatID <= 0 {
		return ports.Note{}, fmt.Errorf("chat_id must be positive: %w", core_errors.ErrInvalidArgument)
	}
	return s.client.CreateNote(ctx, req)
}

func (s *NoteService) SaveNoteFromMessage(ctx context.Context, req ports.SaveNoteFromMessageRequest) (ports.Note, error) {
	ctx, span := tracing.StartSpan(ctx, "notes.save_note_from_message")
	defer span.End()

	if req.MessageID <= 0 {
		return ports.Note{}, fmt.Errorf("message_id must be positive: %w", core_errors.ErrInvalidArgument)
	}
	return s.client.SaveNoteFromMessage(ctx, req)
}

func (s *NoteService) GetNote(ctx context.Context, id int64) (ports.Note, error) {
	ctx, span := tracing.StartSpan(ctx, "note.get_note")
	defer span.End()

	if id <= 0 {
		return ports.Note{}, fmt.Errorf("invalid note id: %w", core_errors.ErrInvalidArgument)
	}
	return s.client.GetNote(ctx, id)
}

func (s *NoteService) ListNotes(ctx context.Context, req ports.ListNotesRequest) (ports.ListNotesResponse, error) {
	ctx, span := tracing.StartSpan(ctx, "note.list_notes")
	defer span.End()

	if req.Limit != nil && (*req.Limit <= 0 || *req.Limit > 200) {
		return ports.ListNotesResponse{}, fmt.Errorf("limit must be between 1 and 200: %w", core_errors.ErrInvalidArgument)
	}
	if req.Offset != nil && *req.Offset < 0 {
		return ports.ListNotesResponse{}, fmt.Errorf("offset must be non-negative: %w", core_errors.ErrInvalidArgument)
	}
	switch req.Source {
	case "", ports.NoteSourceUnspecified, ports.NoteSourceManual, ports.NoteSourceMessage:
	default:
		return ports.ListNotesResponse{}, fmt.Errorf("invalid note source: %w", core_errors.ErrInvalidArgument)
	}
	notes, total, err := s.client.ListNotes(ctx, req)
	if err != nil {
		return ports.ListNotesResponse{}, err
	}
	return ports.ListNotesResponse{Notes: notes, Total: total}, nil
}

func (s *NoteService) UpdateNote(ctx context.Context, id int64, req ports.UpdateNoteRequest) (ports.Note, error) {
	ctx, span := tracing.StartSpan(ctx, "note.update_note")
	defer span.End()

	if id <= 0 {
		return ports.Note{}, fmt.Errorf("invalid note id: %w", core_errors.ErrInvalidArgument)
	}
	if req.Version <= 0 {
		return ports.Note{}, fmt.Errorf("version must be positive: %w", core_errors.ErrInvalidArgument)
	}
	if err := validateContent(req.Title, req.Content); err != nil {
		return ports.Note{}, err
	}
	return s.client.UpdateNote(ctx, id, req)
}

func (s *NoteService) DeleteNote(ctx context.Context, id int64, version *int64) error {
	ctx, span := tracing.StartSpan(ctx, "note.delete_note")
	defer span.End()

	if id <= 0 {
		return fmt.Errorf("invalid note id: %w", core_errors.ErrInvalidArgument)
	}
	if version != nil && *version <= 0 {
		return fmt.Errorf("version must be positive: %w", core_errors.ErrInvalidArgument)
	}
	return s.client.DeleteNote(ctx, id, version)
}

func validateContent(title, content string) error {
	if strings.TrimSpace(title) == "" || len([]rune(title)) > 200 {
		return fmt.Errorf("invalid note title: %w", core_errors.ErrInvalidArgument)
	}
	if strings.TrimSpace(content) == "" || len([]rune(content)) > 100000 {
		return fmt.Errorf("invalid note content: %w", core_errors.ErrInvalidArgument)
	}
	return nil
}
