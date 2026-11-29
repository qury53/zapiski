package notes_service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (s *NoteService) SaveNoteFromMessage(
	ctx context.Context,
	userID int64,
	title string,
	msgID int64,
) (domain.Note, error) {
	if msgID <= 0 {
		return domain.Note{}, core_errors.ErrInvalidArgument
	}

	message, err := s.messageRepository.GetMessage(ctx, msgID)
	if err != nil {
		return domain.Note{}, fmt.Errorf("save note from message: %w", err)
	}

	if message.Role != domain.RoleAssistant {
		return domain.Note{}, core_errors.ErrInvalidArgument
	}

	if strings.TrimSpace(message.Content) == "" {
		return domain.Note{}, core_errors.ErrInvalidArgument
	}

	chat, err := s.chatRepository.GetChat(ctx, message.ChatID)
	if err != nil {
		return domain.Note{}, fmt.Errorf("save note from message: %w", err)
	}

	if int64(chat.UserID) != userID {
		return domain.Note{}, core_errors.ErrNotFound
	}

	title = strings.TrimSpace(title)
	if title == "" {
		title = "Без имени"
	}

	note := domain.NewNoteFromMessage(userID, message, title)

	note, err = s.noteRepository.CreateNote(ctx, note)
	if err != nil {
		s.log.Warn(
			"save note from message: failed to create note",
			slog.Int64("userID", userID),
			slog.Int64("messageID", msgID),
			slog.Any("error", err),
		)

		return domain.Note{}, fmt.Errorf("save note from message: %w", err)
	}

	return note, nil
}
