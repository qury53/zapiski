package ports

import (
	"context"
	"time"
)

type UserStatus string

const (
	UserStatusUnspecified         UserStatus = "AUTH_STATUS_UNSPECIFIED"
	UserStatusActive              UserStatus = "AUTH_STATUS_ACTIVE"
	UserStatusPendingVerification UserStatus = "AUTH_STATUS_PENDING_VERIFICATION"
	UserStatusBlocked             UserStatus = "AUTH_STATUS_BLOCKED"
)

type UserProfile struct {
	UserID       int64      `json:"user_id"`
	Username     string     `json:"username"`
	Email        string     `json:"email"`
	Status       UserStatus `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
	Subscription *time.Time `json:"subscription,omitempty"`
}

type UpdateProfileRequest struct {
	Username *string `json:"username,omitempty"`
}

type UserClient interface {
	GetProfile(ctx context.Context) (UserProfile, error)
	UpdateProfile(ctx context.Context, req UpdateProfileRequest) (UserProfile, error)
}
