package agent_transport

import (
	"context"
	agentV1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	"github.com/qury53/GC_learn/platform/logger"
)

type AgentTransport struct {
	agentV1.UnimplementedAgentServiceServer
	log          *logger.Logger
	agentService AgentService
}

type AgentService interface {
	GenerateCompletion(
		ctx context.Context,
		request domain.ChatRequest,
	) (domain.ChatResponse, error)

	GenerateCompletionStream(
		ctx context.Context,
		request domain.ChatRequest,
		onChunk func(domain.ChatStreamChunk) error,
	) (domain.ChatResponse, error)

	GetChats(
		ctx context.Context,
		user_id int,
		limit *int,
		offset *int,
	) ([]domain.Chat, error)

	GetMessages(
		ctx context.Context,
		chat_id int,
		user_id int,
		limit *int,
		offset *int,
	) ([]domain.Message, error)

	CreateChat(
		ctx context.Context,
		userID int,
		mode domain.ChatMode,
	) (domain.Chat, error)

	DeleteChat(
		ctx context.Context,
		userID int64,
		id int64,
	) error

	GetChatDocuments(
		ctx context.Context,
		chatID int64,
		userID int64,
	) ([]domain.Document, error)
}

func NewAgentTransport(
	service AgentService,
	log *logger.Logger,
) *AgentTransport {
	return &AgentTransport{
		log:          log,
		agentService: service,
	}
}
