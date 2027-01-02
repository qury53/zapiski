package agent_service

import (
	"context"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	agent_metrics "github.com/qury53/GC_learn/agent/internal/core/metrics"
	"github.com/qury53/GC_learn/agent/internal/core/pkg/ai_provider"
	"github.com/qury53/GC_learn/platform/logger"
)

type AgentService struct {
	log                *logger.Logger
	metrics            *agent_metrics.Metrics
	aiProvider         ai_provider.AIProvider
	messageRepository  MessageRepository
	chatRepository     ChatRepository
	documentRepository DocumentRepository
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

type DocumentRepository interface {
	GetDocument(ctx context.Context, id int64, userID int64) (domain.Document, error)
	AttachChatDocuments(ctx context.Context, chatID int64, userID int64, documentIDs []int64) error
	GetChatDocuments(ctx context.Context, chatID int64, userID int64) ([]domain.Document, error)
}

func NewAgentService(
	log *logger.Logger,
	provider ai_provider.AIProvider,
	chatRepository ChatRepository,
	messageRepository MessageRepository,
	documentRepository DocumentRepository,
	metrics *agent_metrics.Metrics,
) *AgentService {
	return &AgentService{
		log:                log,
		metrics:            metrics,
		aiProvider:         provider,
		chatRepository:     chatRepository,
		messageRepository:  messageRepository,
		documentRepository: documentRepository,
	}
}
