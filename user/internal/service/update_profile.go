package user_service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/qury53/GC_learn/platform/errors"
	"github.com/qury53/GC_learn/user/internal/core/domain"
)

func (s *UserService) UpdateProfile(
	ctx context.Context,
	userID int64,
	patch domain.UserPatch,
) (domain.UserProfile, error) {
	if userID < 1 {
		return domain.UserProfile{}, fmt.Errorf("userID has to be positive: %w", errors.ErrInvalidArgument)
	}

	user, err := s.userRepository.GetUserByID(ctx, userID)
	if err != nil {
		return domain.UserProfile{}, fmt.Errorf("update profile: %w", err)
	}

	user.ApplyPatch(patch)
	if err := user.Validate(); err != nil {
		return domain.UserProfile{}, fmt.Errorf(
			"patch is invalid: %w",
			err,
		)
	}

	user, err = s.userRepository.UpdateProfile(ctx, userID, user)
	if err != nil {
		return domain.UserProfile{}, fmt.Errorf(
			"update profile: %w",
			err,
		)
	}

	cacheKey := s.cachClient.GenerateCacheKey("profile", fmt.Sprintf("%d", userID))
	if err := s.cachClient.Set(ctx, cacheKey, user); err != nil {
		s.log.Warn(
			"failed to update profile cache",
			slog.String("method", "UpdateProfile"),
			slog.String("cacheKey", cacheKey),
			slog.Any("error", err),
		)
	}

	return user, nil
}
