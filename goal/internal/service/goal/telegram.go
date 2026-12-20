package service

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/platform/errors"
)

func (s *GoalService) GetTelegramChatID(
	ctx context.Context,
	userID int64,
) (*int64, error) {
	if userID < 1 {
		return nil, fmt.Errorf("userID has to be positive: %w", errors.ErrInvalidArgument)
	}

	chatID, err := s.goalRepository.GetTelegramChatID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get telegram chat id: %w", err)
	}

	return chatID, nil
}

func (s *GoalService) SetTelegramChatID(
	ctx context.Context,
	userID int64,
	chatID *int64,
) (*int64, error) {
	if userID < 1 {
		return nil, fmt.Errorf("userID has to be positive: %w", errors.ErrInvalidArgument)
	}

	if chatID != nil && *chatID <= 0 {
		return nil, fmt.Errorf("telegram chat id has to be positive: %w", errors.ErrInvalidArgument)
	}

	saved, err := s.goalRepository.SetTelegramChatID(ctx, userID, chatID)
	if err != nil {
		return nil, fmt.Errorf("set telegram chat id: %w", err)
	}

	return saved, nil
}
