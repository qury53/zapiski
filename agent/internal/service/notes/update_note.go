package notes_service

import (
	"context"
	"fmt"
	"strings"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (s *NoteService) UpdateNote(
	ctx context.Context,
	notePatch domain.NotePatch,
) (domain.Note, error) {
	if notePatch.ID <= 0 {
		return domain.Note{}, fmt.Errorf(
			"update note: id has to be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if notePatch.UserID <= 0 {
		return domain.Note{}, fmt.Errorf(
			"update note: userID has to be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if notePatch.Version <= 0 {
		return domain.Note{}, fmt.Errorf(
			"update note: version has to be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	notePatch.Title = strings.TrimSpace(notePatch.Title)

	if err := validateTitleContent(notePatch.Title, notePatch.Content); err != nil {
		return domain.Note{}, fmt.Errorf("update note: %w", err)
	}

	note, err := s.noteRepository.UpdateNote(ctx, notePatch)
	if err != nil {
		return domain.Note{}, fmt.Errorf("update note: %w", err)
	}

	return note, nil
}
