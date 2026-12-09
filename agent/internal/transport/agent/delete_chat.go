package agent_transport

import (
	"context"
	agentv1 "shared/pkg/proto/agent/v1"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	"github.com/qury53/GC_learn/platform/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (t *AgentTransport) DeleteChat(
	ctx context.Context,
	req *agentv1.DeleteChatRequest,
) (*emptypb.Empty, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	if err := t.agentService.DeleteChat(
		ctx,
		userID,
		req.GetId(),
	); err != nil {
		return nil, status.Error(core_errors.RespondCode(err), "delete chat error")
	}

	return &emptypb.Empty{}, nil
}
