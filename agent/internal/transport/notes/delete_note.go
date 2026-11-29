package notes_transport

import (
	"context"

	agentv1 "shared/pkg/proto/agent/v1"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	"github.com/qury53/GC_learn/platform/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *NoteTransport) DeleteNote(
	ctx context.Context,
	req *agentv1.DeleteNoteRequest,
) (*agentv1.DeleteNoteResponse, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	if err := t.noteService.DeleteNote(ctx, req.GetId(), userID, req.Version); err != nil {
		return nil, status.Error(core_errors.RespondCode(err), "delete note error")
	}

	return &agentv1.DeleteNoteResponse{}, nil
}
