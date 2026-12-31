package chat

import (
	"context"

	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/logger"
)

type ChatService interface {
	CreateChat(ctx context.Context, req ports.CreateChatRequest) (ports.Chat, error)
	GetChats(ctx context.Context) ([]ports.Chat, error)
	GetMessages(ctx context.Context, chatID int64) ([]ports.Message, error)
	GetChatDocuments(ctx context.Context, chatID int64) ([]ports.Document, error)
	ChatCompletion(
		ctx context.Context,
		chatID int64,
		req ports.ChatCompletionRequest,
		onChunk func(ports.ChatCompletionChunk) error,
	) (ports.ChatCompletionResponse, error)
	DeleteChat(ctx context.Context, chatID int64) error
}

type ChatTransport struct {
	service ChatService
	log     *logger.Logger
}

func NewChatTransport(service ChatService, log *logger.Logger) *ChatTransport {
	return &ChatTransport{service: service, log: log}
}
