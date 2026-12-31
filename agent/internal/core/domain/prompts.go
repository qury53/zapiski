package domain

import (
	agentv1 "shared/pkg/proto/agent/v1"
	"time"
)

type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

type ChatModel string

const (
	ModelUnspecified  ChatModel = ""
	ClaudeFable5      ChatModel = "claude-fable-5"
	ClaudeFable5_1    ChatModel = "claude-fable-5-1"
	ClaudeFable5_2    ChatModel = "claude-fable-5-2"
	ClaudeHaiku5_5    ChatModel = "claude-haiku-5-5"
	ClaudeOpus4_6     ChatModel = "claude-opus-4-6"
	ClaudeOpus4_8     ChatModel = "claude-opus-4-8"
	ClaudeOpus5       ChatModel = "claude-opus-5"
	ClaudeOpus5_5     ChatModel = "claude-opus-5-5"
	ClaudeSonnet4_6   ChatModel = "claude-sonnet-4-6"
	ClaudeSonnet5     ChatModel = "claude-sonnet-5"
	ClaudeSonnet5_5   ChatModel = "claude-sonnet-5-5"
	DeepseekV4Flash   ChatModel = "deepseek-v4-flash"
	DeepseekV4Pro     ChatModel = "deepseek-v4-pro"
	DeepseekV4_1Flash ChatModel = "deepseek-v4.1-flash"
	Gemini3_1Pro      ChatModel = "gemini-3.1-pro"
	Gemini3_8Flash    ChatModel = "gemini-3.8-flash"
	Gemini4Argon      ChatModel = "gemini-4-argon"
	Gemini4Carbon     ChatModel = "gemini-4-carbon"
	KimiK2_6          ChatModel = "kimi-k2.6"
	KimiK2_7Code      ChatModel = "kimi-k2.7-code"
	KimiK3            ChatModel = "kimi-k3"
	KimiK3_1Pro       ChatModel = "kimi-k3.1-pro"
	Gpt6Astra         ChatModel = "gpt-6-astra"
	Gpt6Luna          ChatModel = "gpt-6-luna"
	Gpt6Sol           ChatModel = "gpt-6-sol"
	Gpt6_1Sol         ChatModel = "gpt-6.1-sol"
	Gpt6_2Astra       ChatModel = "gpt-6.2-astra"
	Gpt6_3Astra       ChatModel = "gpt-6.3-astra"
)

func ToDomainChatModel(m agentv1.ChatModel) ChatModel {
	switch m {
	case agentv1.ChatModel_MODEL_UNSPECIFIED:
		return ModelUnspecified
	case agentv1.ChatModel_CLAUDE_FABLE_5:
		return ClaudeFable5
	case agentv1.ChatModel_CLAUDE_FABLE_5_1:
		return ClaudeFable5_1
	case agentv1.ChatModel_CLAUDE_FABLE_5_2:
		return ClaudeFable5_2
	case agentv1.ChatModel_CLAUDE_HAIKU_5_5:
		return ClaudeHaiku5_5
	case agentv1.ChatModel_CLAUDE_OPUS_4_6:
		return ClaudeOpus4_6
	case agentv1.ChatModel_CLAUDE_OPUS_4_8:
		return ClaudeOpus4_8
	case agentv1.ChatModel_CLAUDE_OPUS_5:
		return ClaudeOpus5
	case agentv1.ChatModel_CLAUDE_OPUS_5_5:
		return ClaudeOpus5_5
	case agentv1.ChatModel_CLAUDE_SONNET_4_6:
		return ClaudeSonnet4_6
	case agentv1.ChatModel_CLAUDE_SONNET_5:
		return ClaudeSonnet5
	case agentv1.ChatModel_CLAUDE_SONNET_5_5:
		return ClaudeSonnet5_5
	case agentv1.ChatModel_DEEPSEEK_V4_FLASH:
		return DeepseekV4Flash
	case agentv1.ChatModel_DEEPSEEK_V4_PRO:
		return DeepseekV4Pro
	case agentv1.ChatModel_DEEPSEEK_V4_1_FLASH:
		return DeepseekV4_1Flash
	case agentv1.ChatModel_GEMINI_3_1_PRO:
		return Gemini3_1Pro
	case agentv1.ChatModel_GEMINI_3_8_FLASH:
		return Gemini3_8Flash
	case agentv1.ChatModel_GEMINI_4_ARGON:
		return Gemini4Argon
	case agentv1.ChatModel_GEMINI_4_CARBON:
		return Gemini4Carbon
	case agentv1.ChatModel_KIMI_K_2_6:
		return KimiK2_6
	case agentv1.ChatModel_KIMI_K_2_7_CODE:
		return KimiK2_7Code
	case agentv1.ChatModel_KIMI_K_3:
		return KimiK3
	case agentv1.ChatModel_KIMI_K_3_1_PRO:
		return KimiK3_1Pro
	case agentv1.ChatModel_GPT_6_ASTRA:
		return Gpt6Astra
	case agentv1.ChatModel_GPT_6_LUNA:
		return Gpt6Luna
	case agentv1.ChatModel_GPT_6_SOL:
		return Gpt6Sol
	case agentv1.ChatModel_GPT_6_1_SOL:
		return Gpt6_1Sol
	case agentv1.ChatModel_GPT_6_2_ASTRA:
		return Gpt6_2Astra
	case agentv1.ChatModel_GPT_6_3_ASTRA:
		return Gpt6_3Astra
	default:
		return ModelUnspecified
	}
}

type Message struct {
	CreatedAt time.Time
	Role      Role
	Content   string
	ID        int
	ChatID    int
}

type ChatRequest struct {
	ChatID      *int
	MaxTokens   *int
	Temperature *float64
	Model       ChatModel
	Messages    []Message
	DocumentIDs []int64
	ChatMode    ChatMode
	UserID      int
}

type ChatResponse struct {
	CreatedAt    time.Time
	ThreadID     string
	Model        ChatModel
	Content      string
	FinishReason FinishReason
	Usage        Usage
}

// ChatStreamChunk — очередная порция потокового ответа LLM.
// Content содержит только дельту текста; Done=true у финального чанка с метаданными.
type ChatStreamChunk struct {
	Content      string
	Done         bool
	ThreadID     string
	Model        ChatModel
	FinishReason FinishReason
	Usage        Usage
	CreatedAt    time.Time
}

type FinishReason string

const (
	FinishReasonStop          FinishReason = "stop"
	FinishReasonLength        FinishReason = "length"
	FinishReasonToolCalls     FinishReason = "tool_calls"
	FinishReasonContentFilter FinishReason = "content_filter"
)

type Usage struct {
	InputTokens  int
	OutputTokens int
	TotalTokens  int
	CachedTokens int
}
