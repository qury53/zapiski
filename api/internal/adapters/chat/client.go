package chat

import (
	"context"
	"fmt"
	"time"

	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/logger"
)

type ChatClient struct {
	client agentv1.AgentServiceClient
	log    *logger.Logger
}

func NewChatClient(client agentv1.AgentServiceClient, log *logger.Logger) *ChatClient {
	return &ChatClient{client: client, log: log}
}

func (c *ChatClient) CreateChat(ctx context.Context, req ports.CreateChatRequest) (ports.Chat, error) {
	response, err := c.client.CreateChat(ctx, &agentv1.CreateChatRequest{
		Mode: chatModeToProto(req.Mode),
	})
	if err != nil {
		return ports.Chat{}, fmt.Errorf("create chat: %w", err)
	}

	return fromProtoChat(response.GetChat()), nil
}

func (c *ChatClient) GetChats(ctx context.Context) ([]ports.Chat, error) {
	response, err := c.client.GetChats(ctx, &agentv1.GetChatsRequest{})
	if err != nil {
		return nil, fmt.Errorf("get chats: %w", err)
	}

	chats := make([]ports.Chat, 0, len(response.GetChats()))
	for _, item := range response.GetChats() {
		if item == nil {
			continue
		}
		chats = append(chats, fromProtoChat(item))
	}

	return chats, nil
}

func (c *ChatClient) GetMessages(ctx context.Context, chatID int64) ([]ports.Message, error) {
	response, err := c.client.GetMessages(ctx, &agentv1.GetMessagesRequest{ChatId: chatID})
	if err != nil {
		return nil, fmt.Errorf("get messages: %w", err)
	}

	messages := make([]ports.Message, 0, len(response.GetMessage()))
	for _, item := range response.GetMessage() {
		if item == nil {
			continue
		}
		messages = append(messages, fromProtoMessage(item))
	}

	return messages, nil
}

func (c *ChatClient) ChatCompletion(
	ctx context.Context,
	chatID int64,
	req ports.ChatCompletionRequest,
) (ports.ChatCompletionResponse, error) {
	response, err := c.client.ChatCompletion(ctx, &agentv1.ChatRequest{
		Model: req.Model,
		Messages: []*agentv1.Message{
			{
				Role:    agentv1.Role_ROLE_USER,
				Content: req.Content,
			},
		},
		MaxTokens:   req.MaxTokens,
		Temperature: req.Temperature,
		ChatId:      &chatID,
	})
	if err != nil {
		return ports.ChatCompletionResponse{}, fmt.Errorf("chat completion: %w", err)
	}

	createdAt := time.Now()
	if response.GetCreatedAt() != nil {
		createdAt = response.GetCreatedAt().AsTime()
	}

	return ports.ChatCompletionResponse{
		Content:   response.GetContent(),
		Model:     response.GetModel(),
		CreatedAt: createdAt,
	}, nil
}

func (c *ChatClient) DeleteChat(ctx context.Context, chatID int64) error {
	if _, err := c.client.DeleteChat(ctx, &agentv1.DeleteChatRequest{Id: chatID}); err != nil {
		return fmt.Errorf("delete chat: %w", err)
	}
	return nil
}
