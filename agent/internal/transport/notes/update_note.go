package notes_transport

import (
	"context"
	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	"github.com/qury53/GC_learn/platform/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *NoteTransport) UpdateNote(
	ctx context.Context,
	req *agentv1.UpdateNoteRequest,
) (*agentv1.UpdateNoteResponse, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	notePatch := domain.NotePatch{
		ID:      req.GetId(),
		UserID:  userID,
		Version: req.GetVersion(),
		Title:   req.GetTitle(),
		Content: req.GetContent(),
	}

	note, err := t.noteService.UpdateNote(ctx, notePatch)
	if err != nil {
		return nil, status.Error(core_errors.RespondCode(err), "update note error")
	}

	return ToUpdateNoteResponse(note), nil
}
