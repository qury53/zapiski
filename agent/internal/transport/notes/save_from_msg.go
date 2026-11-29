package notes_transport

import (
	"context"
	agentv1 "shared/pkg/proto/agent/v1"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	"github.com/qury53/GC_learn/platform/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *NoteTransport) SaveNoteFromMessage(
	ctx context.Context,
	req *agentv1.SaveNoteFromMessageRequest,
) (*agentv1.SaveNoteFromMessageResponse, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	note, err := t.noteService.SaveNoteFromMessage(
		ctx,
		userID,
		req.GetTitle(),
		req.MessageId,
	)

	if err != nil {
		return nil, status.Error(core_errors.RespondCode(err), "save note from message error")
	}

	return ToSaveNoteFromMessageResponse(note), nil
}
