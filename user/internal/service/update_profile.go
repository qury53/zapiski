package user_service

import (
	"context"
	"fmt"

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

	return user, nil
}
