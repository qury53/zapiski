package agent_transport

import (
	"log/slog"
	agentV1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	"github.com/qury53/GC_learn/platform/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *AgentTransport) ChatCompletion(
	req *agentV1.ChatRequest,
	stream agentV1.AgentService_ChatCompletionServer,
) error {
	ctx := stream.Context()

	callerID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return status.Error(codes.Unauthenticated, "no identity")
	}

	if req.GetUserId() != 0 && req.GetUserId() != callerID {
		return status.Error(codes.PermissionDenied, "forbidden")
	}

	// Identity берём из токена, а не из запроса.
	req.UserId = callerID

	resp, err := t.agentService.GenerateCompletionStream(
		ctx,
		domain.RequestDtoToDomain(req),
		func(chunk domain.ChatStreamChunk) error {
			return stream.Send(domain.StreamChunkDomainToDto(chunk))
		},
	)
	if err != nil {
		t.log.Warn(
			"generate completion stream error",
			slog.Any("error", err),
		)

		return status.Error(core_errors.RespondCode(err), err.Error())
	}

	return stream.Send(domain.StreamChunkDomainToDto(domain.ChatStreamChunk{
		Done:         true,
		ThreadID:     resp.ThreadID,
		Model:        resp.Model,
		FinishReason: resp.FinishReason,
		Usage:        resp.Usage,
		CreatedAt:    resp.CreatedAt,
	}))
}
