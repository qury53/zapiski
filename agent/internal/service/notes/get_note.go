package notes_service

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (s *NoteService) GetNote(
	ctx context.Context,
	id int64,
	userID int64,
) (domain.Note, error) {
	if id < 1 {
		return domain.Note{}, fmt.Errorf("get note service: %w", core_errors.ErrInvalidArgument)
	}

	note, err := s.noteRepository.GetNote(ctx, id, userID)
	if err != nil {
		return domain.Note{}, fmt.Errorf("get note service: %w", err)
	}

	return note, nil
}
