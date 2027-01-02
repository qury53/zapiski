package notes_service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	agent_metrics "github.com/qury53/GC_learn/agent/internal/core/metrics"
)

func (s *NoteService) CreateNote(
	ctx context.Context,
	note domain.Note,
) (created domain.Note, err error) {
	source := noteSourceLabel(note.Source)
	reason := agent_metrics.ReasonInternalError
	defer func() {
		if s.metrics == nil {
			return
		}

		if err == nil {
			s.metrics.NoteCreatedSuccess(source)
			return
		}

		s.metrics.NoteCreatedFailure(reason, source)
	}()

	if err := validateTitleContent(note.Title, note.Content); err != nil {
		reason = agent_metrics.ReasonInvalidInput
		return domain.Note{}, fmt.Errorf("CreateNote service: %w", err)
	}

	if note.ChatID != nil {
		chat, err := s.chatRepository.GetChat(ctx, int(*note.ChatID))
		if err != nil {
			reason = agent_metrics.ReasonFromError(err)
			return domain.Note{}, fmt.Errorf("CreateNote service: chat not found: %w", err)
		}

		if chat.UserID != int(note.UserID) {
			reason = agent_metrics.ReasonNotFound
			return domain.Note{}, core_errors.ErrNotFound
		}
	}

	created, err = s.noteRepository.CreateNote(ctx, note)
	if err != nil {
		reason = agent_metrics.ReasonFromError(err)
		s.log.Debug(
			"CreateNote service: failed to create note",
			slog.Any("error", err),
		)

		return domain.Note{}, fmt.Errorf("CreateNote service: %w", err)
	}

	return created, nil
}

func noteSourceLabel(source domain.NoteSource) string {
	switch source {
	case domain.NoteSourceManual:
		return agent_metrics.NoteSourceManual
	case domain.NoteSourceMessage:
		return agent_metrics.NoteSourceMessage
	default:
		return agent_metrics.NoteSourceUnspecified
	}
}

func validateTitleContent(title string, content string) error {
	if title == "" || len(title) > 200 || content == "" || len(content) > 100_000 {
		return core_errors.ErrInvalidArgument
	}

	return nil
}
