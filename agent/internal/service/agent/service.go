package agent_service

import (
	"context"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	"github.com/qury53/GC_learn/agent/internal/core/pkg/ai_provider"
	"github.com/qury53/GC_learn/platform/logger"
)

type AgentService struct {
	log               *logger.Logger
	aiProvider        ai_provider.AIProvider
	messageRepository MessageRepository
	chatRepository    ChatRepository
}

type ChatRepository interface {
	CreateChat(ctx context.Context, chat domain.Chat) (domain.Chat, error)
	GetChat(ctx context.Context, chatID int) (domain.Chat, error)
	GetChats(ctx context.Context, userID int, limit int, offset int) ([]domain.Chat, error)
	DeleteChat(ctx context.Context, chatID int, userID int) error
}

type MessageRepository interface {
	Create(ctx context.Context, message domain.Message) (domain.Message, error)
	GetMessages(ctx context.Context, chatID int, limit int, offset int) ([]domain.Message, error)
}

func NewAgentService(
	log *logger.Logger,
	provider ai_provider.AIProvider,
	chatRepository ChatRepository,
	messageRepository MessageRepository,
) *AgentService {
	return &AgentService{
		log:               log,
		aiProvider:        provider,
		chatRepository:    chatRepository,
		messageRepository: messageRepository,
	}
}
