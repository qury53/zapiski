package chat

import (
	"time"

	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/api/internal/core/ports"
	"google.golang.org/protobuf/types/known/timestamppb"
)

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
