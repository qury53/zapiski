package document_transport

import (
	"context"
	agentv1 "shared/pkg/proto/agent/v1"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	"github.com/qury53/GC_learn/platform/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *DocumentTransport) GetDocument(
	ctx context.Context,
	req *agentv1.GetDocumentRequest,
) (*agentv1.GetDocumentResponse, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	document, err := t.documentService.GetDocument(ctx, req.GetDocumentId(), userID)
	if err != nil {
		return nil, status.Error(core_errors.RespondCode(err), "failed to get document")
	}

	return &agentv1.GetDocumentResponse{Document: DocumentToProto(&document)}, nil
}
