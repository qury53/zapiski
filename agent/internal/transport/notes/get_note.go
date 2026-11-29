package notes_transport

import (
	"context"
	agentv1 "shared/pkg/proto/agent/v1"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	"github.com/qury53/GC_learn/platform/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *NoteTransport) GetNote(
	ctx context.Context,
	req *agentv1.GetNoteRequest,
) (*agentv1.GetNoteResponse, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	note, err := t.noteService.GetNote(ctx, req.GetId(), userID)
	if err != nil {
		return nil, status.Error(core_errors.RespondCode(err), "failed to get note")
	}

	return ToGetNoteResponse(note), nil
}
