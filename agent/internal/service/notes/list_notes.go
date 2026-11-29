package notes_service

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

const (
	defaultNotesLimit = 50
	maxNotesLimit     = 200
)

func (s *NoteService) ListNotes(
	ctx context.Context,
	userID int64,
	limit *int,
	offset *int,
	source domain.NoteSource,
	chatID *int64,
) ([]domain.Note, int64, error) {
	if userID <= 0 {
		return nil, 0, fmt.Errorf(
			"list notes: userID has to be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	l := defaultNotesLimit
	if limit != nil {
		l = *limit
	}

	if l <= 0 {
		return nil, 0, fmt.Errorf(
			"list notes: limit has to be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if l > maxNotesLimit {
		l = maxNotesLimit
	}

	o := 0
	if offset != nil {
		o = *offset
	}

	if o < 0 {
		return nil, 0, fmt.Errorf(
			"list notes: offset cannot be negative: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if chatID != nil && *chatID <= 0 {
		return nil, 0, fmt.Errorf(
			"list notes: chatID has to be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	var sourceFilter *domain.NoteSource

	switch source {
	case domain.NoteSourceUnspecified:
		// Без фильтра по источнику.
	case domain.NoteSourceManual, domain.NoteSourceMessage:
		sourceFilter = &source
	default:
		return nil, 0, fmt.Errorf(
			"list notes: unknown source: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	notes, total, err := s.noteRepository.ListNotes(ctx, userID, l, o, sourceFilter, chatID)
	if err != nil {
		return nil, 0, fmt.Errorf("list notes: %w", err)
	}

	return notes, total, nil
}
