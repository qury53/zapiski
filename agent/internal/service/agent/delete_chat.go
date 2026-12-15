package agent_service

import (
	"context"
	"fmt"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (s *AgentService) DeleteChat(
	ctx context.Context,
	userID int64,
	id int64,
) error {
	if userID <= 0 {
		return fmt.Errorf("userID has to be positive: %w", core_errors.ErrInvalidArgument)
	}

	if id <= 0 {
		return fmt.Errorf("chat id has to be positive: %w", core_errors.ErrInvalidArgument)
	}

	if err := s.chatRepository.DeleteChat(ctx, int(id), int(userID)); err != nil {
		return fmt.Errorf("delete chat: %w", err)
	}

	return nil
}
