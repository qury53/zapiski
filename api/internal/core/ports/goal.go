package ports

import (
	"context"
	"time"
)

type Goal struct {
	ID          int64      `json:"id"`
	Version     int64      `json:"version"`
	ParentID    *int64     `json:"parent_id"`
	Title       string     `json:"title"`
	Description *string    `json:"description"`
	Completed   bool       `json:"completed"`
	Reminder    bool       `json:"reminder"`
	RemindAt    *time.Time `json:"remind_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty"`
}

type CreateGoalRequest struct {
	ParentID    *int64     `json:"parent_id,omitempty"`
	Title       string     `json:"title"`
	Description *string    `json:"description,omitempty"`
	Completed   bool       `json:"completed"`
	Reminder    bool       `json:"reminder"`
	RemindAt    *time.Time `json:"remind_at,omitempty"`
}

type UpdateGoalRequest struct {
	Title       *string    `json:"title,omitempty"`
	Description *string    `json:"description,omitempty"`
	Completed   *bool      `json:"completed,omitempty"`
	Reminder    *bool      `json:"reminder,omitempty"`
	RemindAt    *time.Time `json:"remind_at,omitempty"`
}

type ListGoalsResponse struct {
	Goals []Goal `json:"goals"`
}

type TelegramChat struct {
	TelegramChatID *int64 `json:"telegram_chat_id"`
}

type SetTelegramChatRequest struct {
	TelegramChatID *int64 `json:"telegram_chat_id"`
}

type TelegramVerificationRequest struct {
	TelegramID int64 `json:"telegram_id"`
}

type TelegramVerification struct {
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expires_at"`
}

type GoalClient interface {
	CreateGoal(ctx context.Context, req CreateGoalRequest) (Goal, error)
	GetGoal(ctx context.Context, id int64) (Goal, error)
	ListGoals(ctx context.Context) ([]Goal, error)
	UpdateGoal(ctx context.Context, id int64, req UpdateGoalRequest) (Goal, error)
	DeleteGoal(ctx context.Context, id int64) error
	GetTelegramChatID(ctx context.Context) (*int64, error)
	SetTelegramChatID(ctx context.Context, chatID *int64) (*int64, error)
	RequestTelegramVerification(
		ctx context.Context,
		telegramID int64,
	) (TelegramVerification, error)
}
