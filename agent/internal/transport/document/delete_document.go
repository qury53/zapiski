package document_transport

import (
	"context"
	agentv1 "shared/pkg/proto/agent/v1"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	"github.com/qury53/GC_learn/platform/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *DocumentTransport) DeleteDocument(
	ctx context.Context,
	req *agentv1.DeleteDocumentRequest,
) (*agentv1.DeleteDocumentResponse, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	if err := t.documentService.DeleteDocument(
		ctx,
		req.GetDocumentId(),
		userID,
	); err != nil {
		return nil, status.Error(core_errors.RespondCode(err), "delete document error")
	}

	return &agentv1.DeleteDocumentResponse{}, nil
}
