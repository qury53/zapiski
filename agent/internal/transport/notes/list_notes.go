package notes_transport

import (
	"context"
	"log/slog"

	agentv1 "shared/pkg/proto/agent/v1"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	"github.com/qury53/GC_learn/platform/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *NoteTransport) ListNotes(
	ctx context.Context,
	req *agentv1.ListNotesRequest,
) (*agentv1.ListNotesResponse, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	notes, total, err := t.noteService.ListNotes(
		ctx,
		userID,
		int64PtrToIntPtr(req.Limit),
		int64PtrToIntPtr(req.Offset),
		fromProtoNoteSource(req.GetSource()),
		req.ChatId,
	)
	if err != nil {
		t.log.Warn(
			"failed to list notes",
			slog.Int64("userID", userID),
			slog.Any("error", err),
		)

		return nil, status.Error(core_errors.RespondCode(err), "failed to list notes")
	}

	return ToListNotesResponse(notes, total), nil
}
