package chat

import (
	"context"
	"fmt"
	"strings"

	core_errors "github.com/qury53/GC_learn/api/internal/core/errors"
	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/logger"
)

type ChatService struct {
	client ports.ChatClient
	log    *logger.Logger
}

func NewChatService(client ports.ChatClient, log *logger.Logger) *ChatService {
	return &ChatService{client: client, log: log}
}

func (s *ChatService) CreateChat(ctx context.Context, req ports.CreateChatRequest) (ports.Chat, error) {
	switch req.Mode {
	case "":
		req.Mode = ports.ChatModeFull
	case ports.ChatModeFull, ports.ChatModeSupport:
	default:
		return ports.Chat{}, fmt.Errorf("invalid chat mode: %w", core_errors.ErrInvalidArgument)
	}
	return s.client.CreateChat(ctx, req)
}

func (s *ChatService) GetChats(ctx context.Context) ([]ports.Chat, error) {
	return s.client.GetChats(ctx)
}

func (s *ChatService) GetMessages(ctx context.Context, chatID int64) ([]ports.Message, error) {
	if chatID <= 0 {
		return nil, fmt.Errorf("invalid chat id: %w", core_errors.ErrInvalidArgument)
	}
	return s.client.GetMessages(ctx, chatID)
}

func (s *ChatService) GetChatDocuments(
	ctx context.Context,
	chatID int64,
) ([]ports.Document, error) {
	if chatID <= 0 {
		return nil, fmt.Errorf("invalid chat id: %w", core_errors.ErrInvalidArgument)
	}
	return s.client.GetChatDocuments(ctx, chatID)
}

func (s *ChatService) ChatCompletion(
	ctx context.Context,
	chatID int64,
	req ports.ChatCompletionRequest,
	onChunk func(ports.ChatCompletionChunk) error,
) (ports.ChatCompletionResponse, error) {
	if chatID <= 0 {
		return ports.ChatCompletionResponse{}, fmt.Errorf("invalid chat id: %w", core_errors.ErrInvalidArgument)
	}

	if len(req.DocumentIDs) > 5 {
		return ports.ChatCompletionResponse{}, fmt.Errorf("too many documents, max 5: %w", core_errors.ErrInvalidArgument)
	}
	for _, id := range req.DocumentIDs {
		if id <= 0 {
			return ports.ChatCompletionResponse{}, fmt.Errorf("invalid document id: %w", core_errors.ErrInvalidArgument)
		}
	}

	req.Content = strings.TrimSpace(req.Content)
	if req.Content == "" && len(req.DocumentIDs) > 0 {
		req.Content = "Проанализируй прикреплённый документ."
	}
	if req.Content == "" || len([]rune(req.Content)) > 20000 {
		return ports.ChatCompletionResponse{}, fmt.Errorf("invalid message content: %w", core_errors.ErrInvalidArgument)
	}
	req.Model = strings.TrimSpace(req.Model)
	if len([]rune(req.Model)) > 100 {
		return ports.ChatCompletionResponse{}, fmt.Errorf("invalid model: %w", core_errors.ErrInvalidArgument)
	}
	return s.client.ChatCompletion(ctx, chatID, req, onChunk)
}

func (s *ChatService) DeleteChat(ctx context.Context, chatID int64) error {
	if chatID <= 0 {
		return fmt.Errorf("invalid chat id: %w", core_errors.ErrInvalidArgument)
	}
	return s.client.DeleteChat(ctx, chatID)
}
