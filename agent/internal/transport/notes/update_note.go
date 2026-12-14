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
	_, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	return nil, status.Error(codes.Unimplemented, "UpdateNote is not implemented yet")
}
