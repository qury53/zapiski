package notes_service

import (
	"context"
	"fmt"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (s *NoteService) DeleteNote(
	ctx context.Context,
	id int64,
	userID int64,
	version *int64,
) error {
	if id <= 0 {
		return fmt.Errorf(
			"delete note: id has to be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if userID <= 0 {
		return fmt.Errorf(
			"delete note: userID has to be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if version != nil && *version <= 0 {
		return fmt.Errorf(
			"delete note: version has to be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if err := s.noteRepository.DeleteNote(ctx, id, userID, version); err != nil {
		return fmt.Errorf("delete note: %w", err)
	}

	return nil
}
