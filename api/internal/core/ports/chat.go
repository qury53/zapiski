package ports

import (
	"context"
	"time"
)

type ChatMode string

const (
	ChatModeUnspecified ChatMode = "unspecified"
	ChatModeSupport     ChatMode = "support"
	ChatModeFull        ChatMode = "full"
)

type MessageRole string

const (
	MessageRoleUnspecified MessageRole = "unspecified"
	MessageRoleSystem      MessageRole = "system"
	MessageRoleUser        MessageRole = "user"
	MessageRoleAssistant   MessageRole = "assistant"
	MessageRoleTool        MessageRole = "tool"
)

type Chat struct {
	ID        int64     `json:"id"`
	Version   int64     `json:"version"`
	Mode      ChatMode  `json:"mode"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Message struct {
	ID        int64       `json:"id"`
	ChatID    int64       `json:"chat_id"`
	Role      MessageRole `json:"role"`
	Content   string      `json:"content"`
	CreatedAt time.Time   `json:"created_at"`
}

type CreateChatRequest struct {
	Mode ChatMode `json:"mode"`
}

type ChatCompletionRequest struct {
	Content     string   `json:"content"`
	Model       string   `json:"model,omitempty"`
	MaxTokens   *int32   `json:"max_tokens,omitempty"`
	Temperature *float64 `json:"temperature,omitempty"`
	DocumentIDs []int64  `json:"document_ids,omitempty"`
}

type ChatCompletionResponse struct {
	Content   string    `json:"content"`
	Model     string    `json:"model"`
	CreatedAt time.Time `json:"created_at"`
}

// ChatCompletionChunk — дельта потокового ответа ассистента.
type ChatCompletionChunk struct {
	Content string
}

type ChatClient interface {
	CreateChat(ctx context.Context, req CreateChatRequest) (Chat, error)
	GetChats(ctx context.Context) ([]Chat, error)
	GetMessages(ctx context.Context, chatID int64) ([]Message, error)
	GetChatDocuments(ctx context.Context, chatID int64) ([]Document, error)
	ChatCompletion(
		ctx context.Context,
		chatID int64,
		req ChatCompletionRequest,
		onChunk func(ChatCompletionChunk) error,
	) (ChatCompletionResponse, error)
	DeleteChat(ctx context.Context, chatID int64) error
}
