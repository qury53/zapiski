package agent_transport

import (
	"context"
	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	"github.com/qury53/GC_learn/platform/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *AgentTransport) CreateChat(
	ctx context.Context,
	req *agentv1.CreateChatRequest,
) (*agentv1.CreateChatResponse, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	chat, err := t.agentService.CreateChat(ctx, int(userID), domain.ChatMode(req.GetMode()))
	if err != nil {
		return nil, status.Error(core_errors.RespondCode(err), "create chat  error")
	}

	return &agentv1.CreateChatResponse{Chat: ToProtoChat(chat)}, nil
}
