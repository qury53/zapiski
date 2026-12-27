package domain

import (
	agentv1 "shared/pkg/proto/agent/v1"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func ToProtoChatModel(m ChatModel) agentv1.ChatModel {
	switch m {
	case ClaudeFable5:
		return agentv1.ChatModel_CLAUDE_FABLE_5
	case ClaudeFable5_1:
		return agentv1.ChatModel_CLAUDE_FABLE_5_1
	case ClaudeFable5_2:
		return agentv1.ChatModel_CLAUDE_FABLE_5_2
	case ClaudeHaiku5_5:
		return agentv1.ChatModel_CLAUDE_HAIKU_5_5
	case ClaudeOpus4_6:
		return agentv1.ChatModel_CLAUDE_OPUS_4_6
	case ClaudeOpus4_8:
		return agentv1.ChatModel_CLAUDE_OPUS_4_8
	case ClaudeOpus5:
		return agentv1.ChatModel_CLAUDE_OPUS_5
	case ClaudeOpus5_5:
		return agentv1.ChatModel_CLAUDE_OPUS_5_5
	case ClaudeSonnet4_6:
		return agentv1.ChatModel_CLAUDE_SONNET_4_6
	case ClaudeSonnet5:
		return agentv1.ChatModel_CLAUDE_SONNET_5
	case ClaudeSonnet5_5:
		return agentv1.ChatModel_CLAUDE_SONNET_5_5
	case DeepseekV4Flash:
		return agentv1.ChatModel_DEEPSEEK_V4_FLASH
	case DeepseekV4Pro:
		return agentv1.ChatModel_DEEPSEEK_V4_PRO
	case DeepseekV4_1Flash:
		return agentv1.ChatModel_DEEPSEEK_V4_1_FLASH
	case Gemini3_1Pro:
		return agentv1.ChatModel_GEMINI_3_1_PRO
	case Gemini3_8Flash:
		return agentv1.ChatModel_GEMINI_3_8_FLASH
	case Gemini4Argon:
		return agentv1.ChatModel_GEMINI_4_ARGON
	case Gemini4Carbon:
		return agentv1.ChatModel_GEMINI_4_CARBON
	case KimiK2_6:
		return agentv1.ChatModel_KIMI_K_2_6
	case KimiK2_7Code:
		return agentv1.ChatModel_KIMI_K_2_7_CODE
	case KimiK3:
		return agentv1.ChatModel_KIMI_K_3
	case KimiK3_1Pro:
		return agentv1.ChatModel_KIMI_K_3_1_PRO
	case Gpt6Astra:
		return agentv1.ChatModel_GPT_6_ASTRA
	case Gpt6Luna:
		return agentv1.ChatModel_GPT_6_LUNA
	case Gpt6Sol:
		return agentv1.ChatModel_GPT_6_SOL
	case Gpt6_1Sol:
		return agentv1.ChatModel_GPT_6_1_SOL
	case Gpt6_2Astra:
		return agentv1.ChatModel_GPT_6_2_ASTRA
	case Gpt6_3Astra:
		return agentv1.ChatModel_GPT_6_3_ASTRA
	default:
		return agentv1.ChatModel_MODEL_UNSPECIFIED
	}
}

func RequestDtoToDomain(dto *agentv1.ChatRequest) ChatRequest {
	if dto == nil {
		return ChatRequest{}
	}

	messages := make([]Message, 0, len(dto.GetMessages()))

	for _, msg := range dto.GetMessages() {
		messages = append(messages, Message{
			Role:    RoleFromProto(msg.GetRole()),
			Content: msg.GetContent(),
		})
	}

	result := ChatRequest{
		Model:       ToDomainChatModel(dto.Model),
		Messages:    messages,
		DocumentIDs: append([]int64(nil), dto.GetDocumentIds()...),
		UserID:      int(dto.GetUserId()),
		ChatMode:    ChatModeFromProto(dto.GetMode()),
	}

	if dto.GetChatId() > 0 {
		chatID := int(dto.GetChatId())
		result.ChatID = &chatID
	}

	if dto.MaxTokens != nil {
		maxTokens := int(*dto.MaxTokens)
		result.MaxTokens = &maxTokens
	}

	if dto.Temperature != nil {
		temperature := *dto.Temperature
		result.Temperature = &temperature
	}

	return result
}

// ChatModeFromProto маппит protobuf enum в доменный режим чата.
// UNSPECIFIED означает «как в БД по умолчанию» — full.
func ChatModeFromProto(mode agentv1.ChatMode) ChatMode {
	switch mode {
	case agentv1.ChatMode_CHAT_MODE_SUPPORT:
		return ModeSupport
	case agentv1.ChatMode_CHAT_MODE_FULL:
		return ModeFull
	default:
		return ModeFull
	}
}

func RoleFromProto(role agentv1.Role) Role {
	switch role {
	case agentv1.Role_ROLE_SYSTEM:
		return RoleSystem
	case agentv1.Role_ROLE_USER:
		return RoleUser
	case agentv1.Role_ROLE_ASSISTANT:
		return RoleAssistant
	case agentv1.Role_ROLE_TOOL:
		return RoleTool
	case agentv1.Role_ROLE_UNSPECIFIED:
		fallthrough
	default:
		return ""
	}
}

func StreamChunkDomainToDto(chunk ChatStreamChunk) *agentv1.ChatStreamChunk {
	return &agentv1.ChatStreamChunk{
		Content:      chunk.Content,
		Done:         chunk.Done,
		ThreadId:     chunk.ThreadID,
		Model:        ToProtoChatModel(chunk.Model),
		FinishReason: FinishReasonToProto(chunk.FinishReason),
		Usage:        UsageToProto(chunk.Usage),
		CreatedAt:    timestamppb.New(chunk.CreatedAt),
	}
}

func FinishReasonFromProto(reason agentv1.FinishReason) FinishReason {
	switch reason {
	case agentv1.FinishReason_FINISH_REASON_STOP:
		return FinishReasonStop
	case agentv1.FinishReason_FINISH_REASON_LENGTH:
		return FinishReasonLength
	case agentv1.FinishReason_FINISH_REASON_TOOL_CALLS:
		return FinishReasonToolCalls
	case agentv1.FinishReason_FINISH_REASON_CONTENT_FILTER:
		return FinishReasonContentFilter
	case agentv1.FinishReason_FINISH_REASON_UNSPECIFIED:
		fallthrough
	default:
		return ""
	}
}

func UsageFromProto(dto *agentv1.Usage) Usage {
	if dto == nil {
		return Usage{}
	}

	return Usage{
		InputTokens:  int(dto.GetInputTokens()),
		OutputTokens: int(dto.GetOutputTokens()),
		TotalTokens:  int(dto.GetTotalTokens()),
		CachedTokens: int(dto.GetCachedTokens()),
	}
}

func FinishReasonToProto(reason FinishReason) agentv1.FinishReason {
	switch reason {
	case FinishReasonStop:
		return agentv1.FinishReason_FINISH_REASON_STOP
	case FinishReasonLength:
		return agentv1.FinishReason_FINISH_REASON_LENGTH
	case FinishReasonToolCalls:
		return agentv1.FinishReason_FINISH_REASON_TOOL_CALLS
	case FinishReasonContentFilter:
		return agentv1.FinishReason_FINISH_REASON_CONTENT_FILTER
	default:
		return agentv1.FinishReason_FINISH_REASON_UNSPECIFIED
	}
}

func UsageToProto(usage Usage) *agentv1.Usage {
	return &agentv1.Usage{
		InputTokens:  int32(usage.InputTokens),
		OutputTokens: int32(usage.OutputTokens),
		TotalTokens:  int32(usage.TotalTokens),
		CachedTokens: int32(usage.CachedTokens),
	}
}
