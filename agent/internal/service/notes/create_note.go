package notes_service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (s *NoteService) CreateNote(
	ctx context.Context,
	note domain.Note,
) (domain.Note, error) {
	if err := validateTitleContent(note.Title, note.Content); err != nil {
		return domain.Note{}, fmt.Errorf("CreateNote service: %w", err)
	}

	if note.ChatID != nil {
		chat, err := s.chatRepository.GetChat(ctx, int(*note.ChatID))
		if err != nil {
			return domain.Note{}, fmt.Errorf("CreateNote service: chat not found: %w", err)
		}

		if chat.UserID != int(note.UserID) {
			return domain.Note{}, core_errors.ErrNotFound
		}
	}

	note, err := s.noteRepository.CreateNote(ctx, note)
	if err != nil {
		s.log.Debug(
			"CreateNote service: failed to create note",
			slog.Any("error", err),
		)

		return domain.Note{}, fmt.Errorf("CreateNote service: %w", err)
	}

	return note, nil
}

func validateTitleContent(title string, content string) error {
	if title == "" || len(title) > 200 || content == "" || len(content) > 100_000 {
		return core_errors.ErrInvalidArgument
	}

	return nil
}
