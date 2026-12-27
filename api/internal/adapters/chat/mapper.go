package chat

import (
	"fmt"
	"strings"
	"time"

	agentv1 "shared/pkg/proto/agent/v1"

	core_errors "github.com/qury53/GC_learn/api/internal/core/errors"
	"github.com/qury53/GC_learn/api/internal/core/ports"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func chatModelToProto(model string) (agentv1.ChatModel, error) {
	switch strings.TrimSpace(model) {
	case "":
		return agentv1.ChatModel_MODEL_UNSPECIFIED, nil
	case "claude-fable-5":
		return agentv1.ChatModel_CLAUDE_FABLE_5, nil
	case "claude-fable-5-1":
		return agentv1.ChatModel_CLAUDE_FABLE_5_1, nil
	case "claude-fable-5-2":
		return agentv1.ChatModel_CLAUDE_FABLE_5_2, nil
	case "claude-haiku-5-5":
		return agentv1.ChatModel_CLAUDE_HAIKU_5_5, nil
	case "claude-opus-4-6":
		return agentv1.ChatModel_CLAUDE_OPUS_4_6, nil
	case "claude-opus-4-8":
		return agentv1.ChatModel_CLAUDE_OPUS_4_8, nil
	case "claude-opus-5":
		return agentv1.ChatModel_CLAUDE_OPUS_5, nil
	case "claude-opus-5-5":
		return agentv1.ChatModel_CLAUDE_OPUS_5_5, nil
	case "claude-sonnet-4-6":
		return agentv1.ChatModel_CLAUDE_SONNET_4_6, nil
	case "claude-sonnet-5":
		return agentv1.ChatModel_CLAUDE_SONNET_5, nil
	case "claude-sonnet-5-5":
		return agentv1.ChatModel_CLAUDE_SONNET_5_5, nil
	case "deepseek-v4-flash":
		return agentv1.ChatModel_DEEPSEEK_V4_FLASH, nil
	case "deepseek-v4-pro":
		return agentv1.ChatModel_DEEPSEEK_V4_PRO, nil
	case "deepseek-v4.1-flash":
		return agentv1.ChatModel_DEEPSEEK_V4_1_FLASH, nil
	case "gemini-3.1-pro":
		return agentv1.ChatModel_GEMINI_3_1_PRO, nil
	case "gemini-3.8-flash":
		return agentv1.ChatModel_GEMINI_3_8_FLASH, nil
	case "gemini-4-argon":
		return agentv1.ChatModel_GEMINI_4_ARGON, nil
	case "gemini-4-carbon":
		return agentv1.ChatModel_GEMINI_4_CARBON, nil
	case "kimi-k2.6":
		return agentv1.ChatModel_KIMI_K_2_6, nil
	case "kimi-k2.7-code":
		return agentv1.ChatModel_KIMI_K_2_7_CODE, nil
	case "kimi-k3":
		return agentv1.ChatModel_KIMI_K_3, nil
	case "kimi-k3.1-pro":
		return agentv1.ChatModel_KIMI_K_3_1_PRO, nil
	case "gpt-6-astra":
		return agentv1.ChatModel_GPT_6_ASTRA, nil
	case "gpt-6-luna":
		return agentv1.ChatModel_GPT_6_LUNA, nil
	case "gpt-6-sol":
		return agentv1.ChatModel_GPT_6_SOL, nil
	case "gpt-6.1-sol":
		return agentv1.ChatModel_GPT_6_1_SOL, nil
	case "gpt-6.2-astra":
		return agentv1.ChatModel_GPT_6_2_ASTRA, nil
	case "gpt-6.3-astra":
		return agentv1.ChatModel_GPT_6_3_ASTRA, nil
	default:
		return agentv1.ChatModel_MODEL_UNSPECIFIED, fmt.Errorf(
			"unsupported model %q: %w",
			model,
			core_errors.ErrInvalidArgument,
		)
	}
}

func chatModelFromProto(model agentv1.ChatModel) string {
	switch model {
	case agentv1.ChatModel_CLAUDE_FABLE_5:
		return "claude-fable-5"
	case agentv1.ChatModel_CLAUDE_FABLE_5_1:
		return "claude-fable-5-1"
	case agentv1.ChatModel_CLAUDE_FABLE_5_2:
		return "claude-fable-5-2"
	case agentv1.ChatModel_CLAUDE_HAIKU_5_5:
		return "claude-haiku-5-5"
	case agentv1.ChatModel_CLAUDE_OPUS_4_6:
		return "claude-opus-4-6"
	case agentv1.ChatModel_CLAUDE_OPUS_4_8:
		return "claude-opus-4-8"
	case agentv1.ChatModel_CLAUDE_OPUS_5:
		return "claude-opus-5"
	case agentv1.ChatModel_CLAUDE_OPUS_5_5:
		return "claude-opus-5-5"
	case agentv1.ChatModel_CLAUDE_SONNET_4_6:
		return "claude-sonnet-4-6"
	case agentv1.ChatModel_CLAUDE_SONNET_5:
		return "claude-sonnet-5"
	case agentv1.ChatModel_CLAUDE_SONNET_5_5:
		return "claude-sonnet-5-5"
	case agentv1.ChatModel_DEEPSEEK_V4_FLASH:
		return "deepseek-v4-flash"
	case agentv1.ChatModel_DEEPSEEK_V4_PRO:
		return "deepseek-v4-pro"
	case agentv1.ChatModel_DEEPSEEK_V4_1_FLASH:
		return "deepseek-v4.1-flash"
	case agentv1.ChatModel_GEMINI_3_1_PRO:
		return "gemini-3.1-pro"
	case agentv1.ChatModel_GEMINI_3_8_FLASH:
		return "gemini-3.8-flash"
	case agentv1.ChatModel_GEMINI_4_ARGON:
		return "gemini-4-argon"
	case agentv1.ChatModel_GEMINI_4_CARBON:
		return "gemini-4-carbon"
	case agentv1.ChatModel_KIMI_K_2_6:
		return "kimi-k2.6"
	case agentv1.ChatModel_KIMI_K_2_7_CODE:
		return "kimi-k2.7-code"
	case agentv1.ChatModel_KIMI_K_3:
		return "kimi-k3"
	case agentv1.ChatModel_KIMI_K_3_1_PRO:
		return "kimi-k3.1-pro"
	case agentv1.ChatModel_GPT_6_ASTRA:
		return "gpt-6-astra"
	case agentv1.ChatModel_GPT_6_LUNA:
		return "gpt-6-luna"
	case agentv1.ChatModel_GPT_6_SOL:
		return "gpt-6-sol"
	case agentv1.ChatModel_GPT_6_1_SOL:
		return "gpt-6.1-sol"
	case agentv1.ChatModel_GPT_6_2_ASTRA:
		return "gpt-6.2-astra"
	case agentv1.ChatModel_GPT_6_3_ASTRA:
		return "gpt-6.3-astra"
	default:
		return ""
	}
}

func fromProtoChat(chat *agentv1.Chat) ports.Chat {
	if chat == nil {
		return ports.Chat{}
	}

	return ports.Chat{
		ID:        chat.GetId(),
		Version:   chat.GetVersion(),
		Mode:      chatModeFromProto(chat.GetMode()),
		CreatedAt: protoTime(chat.GetCreatedAt()),
		UpdatedAt: protoTime(chat.GetUpdatedAt()),
	}
}

func fromProtoDocument(document *agentv1.Document) ports.Document {
	if document == nil {
		return ports.Document{}
	}

	var createdAt time.Time
	if document.GetCreatedAt() != nil {
		createdAt = document.GetCreatedAt().AsTime()
	}

	var updatedAt time.Time
	if document.GetUpdatedAt() != nil {
		updatedAt = document.GetUpdatedAt().AsTime()
	}

	status := ports.DocumentStatusUnspecified
	switch document.GetStatus() {
	case agentv1.DocumentStatus_DOCUMENT_STATUS_PENDING:
		status = ports.DocumentStatusPending
	case agentv1.DocumentStatus_DOCUMENT_STATUS_READY:
		status = ports.DocumentStatusReady
	case agentv1.DocumentStatus_DOCUMENT_STATUS_FAILED:
		status = ports.DocumentStatusFailed
	}

	return ports.Document{
		ID:        document.GetId(),
		Filename:  document.GetFilename(),
		MimeType:  document.GetMimeType(),
		SizeBytes: document.GetSizeBytes(),
		Status:    status,
		Error:     document.Error,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
}

func fromProtoMessage(message *agentv1.Message) ports.Message {
	if message == nil {
		return ports.Message{}
	}

	return ports.Message{
		ID:        message.GetId(),
		ChatID:    message.GetChatId(),
		Role:      roleFromProto(message.GetRole()),
		Content:   message.GetContent(),
		CreatedAt: protoTime(message.GetCreatedAt()),
	}
}

func chatModeFromProto(mode agentv1.ChatMode) ports.ChatMode {
	switch mode {
	case agentv1.ChatMode_CHAT_MODE_SUPPORT:
		return ports.ChatModeSupport
	case agentv1.ChatMode_CHAT_MODE_FULL:
		return ports.ChatModeFull
	default:
		return ports.ChatModeUnspecified
	}
}

func chatModeToProto(mode ports.ChatMode) agentv1.ChatMode {
	switch mode {
	case ports.ChatModeSupport:
		return agentv1.ChatMode_CHAT_MODE_SUPPORT
	case ports.ChatModeFull:
		return agentv1.ChatMode_CHAT_MODE_FULL
	default:
		return agentv1.ChatMode_CHAT_MODE_UNSPECIFIED
	}
}

func roleFromProto(role agentv1.Role) ports.MessageRole {
	switch role {
	case agentv1.Role_ROLE_SYSTEM:
		return ports.MessageRoleSystem
	case agentv1.Role_ROLE_USER:
		return ports.MessageRoleUser
	case agentv1.Role_ROLE_ASSISTANT:
		return ports.MessageRoleAssistant
	case agentv1.Role_ROLE_TOOL:
		return ports.MessageRoleTool
	default:
		return ports.MessageRoleUnspecified
	}
}

func protoTime(value *timestamppb.Timestamp) time.Time {
	if value == nil {
		return time.Time{}
	}
	return value.AsTime()
}
