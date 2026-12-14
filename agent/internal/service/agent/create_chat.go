package agent_service

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

func (s *AgentService) CreateChat(
	ctx context.Context,
	userID int,
	mode domain.ChatMode,
) (domain.Chat, error) {
	chat, err := s.chatRepository.CreateChat(
		ctx,
		domain.NewChatUninitialized(
			userID,
			mode,
		),
	)

	if err != nil {
		return domain.Chat{}, fmt.Errorf("create chat serivce: %w", err)
	}

	return chat, nil
}
