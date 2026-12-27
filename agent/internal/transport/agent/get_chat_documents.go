package agent_transport

import (
	"context"
	"log/slog"
	agentV1 "shared/pkg/proto/agent/v1"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	document_transport "github.com/qury53/GC_learn/agent/internal/transport/document"
	"github.com/qury53/GC_learn/platform/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *AgentTransport) GetChatDocuments(
	ctx context.Context,
	req *agentV1.GetChatDocumentsRequest,
) (*agentV1.GetChatDocumentsResponse, error) {
	callerID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	documents, err := t.agentService.GetChatDocuments(
		ctx,
		req.GetChatId(),
		callerID,
	)
	if err != nil {
		t.log.Warn(
			"failed to get chat documents",
			slog.Int64("chatID", req.GetChatId()),
			slog.Any("error", err),
		)

		return nil, status.Error(core_errors.RespondCode(err), "failed to get chat documents")
	}

	pbDocuments := make([]*agentV1.Document, 0, len(documents))
	for i := range documents {
		pbDocuments = append(pbDocuments, document_transport.DocumentToProto(&documents[i]))
	}

	return &agentV1.GetChatDocumentsResponse{
		Documents: pbDocuments,
	}, nil
}
