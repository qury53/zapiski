package user_service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/qury53/GC_learn/platform/errors"
	"github.com/qury53/GC_learn/user/internal/core/domain"
)

func (s *UserService) SetSubscription(
	ctx context.Context,
	userID int64,
	days int64,
) (domain.UserProfile, error) {
	if userID < 1 {
		return domain.UserProfile{}, fmt.Errorf(
			"userID has to be positive: %w",
			errors.ErrInvalidArgument,
		)
	}

	if days < 7 || days > 365 {
		return domain.UserProfile{}, fmt.Errorf(
			"days has to be between 7 and 365: %w",
			errors.ErrInvalidArgument,
		)
	}

	profile, err := s.userRepository.SetSubscription(ctx, userID, days)
	if err != nil {
		return domain.UserProfile{}, fmt.Errorf(
			"SetSubscription error: %w",
			err,
		)
	}

	cacheKey := s.cachClient.GenerateCacheKey("profile", fmt.Sprintf("%d", userID))
	if err := s.cachClient.Set(ctx, cacheKey, profile); err != nil {
		s.log.Warn(
			"failed to update profile cache",
			slog.String("method", "SetSubscription"),
			slog.String("cacheKey", cacheKey),
			slog.Any("error", err),
		)
	}

	return profile, nil
}
