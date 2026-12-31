package user

import (
	"context"
	"fmt"
	userv1 "shared/pkg/proto/user/v1"
	"time"

	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/logger"
)

type UserClient struct {
	client userv1.UserClient
	log    *logger.Logger
}

func NewUserClient(client userv1.UserClient, log *logger.Logger) *UserClient {
	return &UserClient{client: client, log: log}
}

func (c *UserClient) GetProfile(ctx context.Context) (ports.UserProfile, error) {
	response, err := c.client.GetUserByID(ctx, &userv1.GetUserByIDRequest{})
	if err != nil {
		return ports.UserProfile{}, fmt.Errorf("get profile: %w", err)
	}

	return fromProtoProfile(response.GetUser()), nil
}

func (c *UserClient) UpdateProfile(
	ctx context.Context,
	req ports.UpdateProfileRequest,
) (ports.UserProfile, error) {
	response, err := c.client.UpdateProfile(ctx, &userv1.UpdateProfileRequest{
		Username: req.Username,
	})
	if err != nil {
		return ports.UserProfile{}, fmt.Errorf("update profile: %w", err)
	}

	return fromProtoProfile(response.GetProfile()), nil
}

func fromProtoProfile(profile *userv1.UserProfile) ports.UserProfile {
	if profile == nil {
		return ports.UserProfile{}
	}

	createdAt := time.Time{}
	if profile.GetCreatedAt() != nil {
		createdAt = profile.GetCreatedAt().AsTime()
	}

	var subscription *time.Time
	if profile.GetSubscription() != nil {
		value := profile.GetSubscription().AsTime()
		subscription = &value
	}

	return ports.UserProfile{
		UserID:       profile.GetId(),
		Username:     profile.GetUsername(),
		Email:        profile.GetEmail(),
		Status:       fromProtoStatus(profile.GetState()),
		CreatedAt:    createdAt,
		Subscription: subscription,
	}
}

func fromProtoStatus(status userv1.VerificationStatus) ports.UserStatus {
	switch status {
	case userv1.VerificationStatus_VERIFICATION_STATUS_ACTIVE:
		return ports.UserStatusActive
	case userv1.VerificationStatus_VERIFICATION_STATUS_PENDING_VERIFICATION:
		return ports.UserStatusPendingVerification
	case userv1.VerificationStatus_VERIFICATION_STATUS_BLOCKED:
		return ports.UserStatusBlocked
	default:
		return ports.UserStatusUnspecified
	}
}
