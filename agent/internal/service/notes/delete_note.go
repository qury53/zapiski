package notes_service

import (
	"context"
	"fmt"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	agent_metrics "github.com/qury53/GC_learn/agent/internal/core/metrics"
)

func (s *NoteService) DeleteNote(
	ctx context.Context,
	id int64,
	userID int64,
	version *int64,
) (err error) {
	reason := agent_metrics.ReasonInternalError
	defer func() {
		if s.metrics == nil {
			return
		}

		if err == nil {
			s.metrics.NoteDeletedSuccess()
			return
		}

		s.metrics.NoteDeletedFailure(reason)
	}()

	if id <= 0 {
		reason = agent_metrics.ReasonInvalidInput
		return fmt.Errorf(
			"delete note: id has to be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if userID <= 0 {
		reason = agent_metrics.ReasonInvalidInput
		return fmt.Errorf(
			"delete note: userID has to be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if version != nil && *version <= 0 {
		reason = agent_metrics.ReasonInvalidInput
		return fmt.Errorf(
			"delete note: version has to be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if err := s.noteRepository.DeleteNote(ctx, id, userID, version); err != nil {
		reason = agent_metrics.ReasonFromError(err)
		return fmt.Errorf("delete note: %w", err)
	}

	return nil
}
