package goal

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	core_errors "github.com/qury53/GC_learn/api/internal/core/errors"
	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/logger"
	"github.com/qury53/GC_learn/platform/tracing"
)

type GoalService struct {
	client ports.GoalClient
	log    *logger.Logger
}

func NewGoalService(client ports.GoalClient, log *logger.Logger) *GoalService {
	return &GoalService{client: client, log: log}
}

func (s *GoalService) CreateGoal(
	ctx context.Context,
	req ports.CreateGoalRequest,
) (ports.Goal, error) {
	ctx, span := tracing.StartSpan(ctx, "goal.create_goal")
	defer span.End()

	if req.ParentID != nil && *req.ParentID <= 0 {
		return ports.Goal{}, fmt.Errorf("parent_id must be positive: %w", core_errors.ErrInvalidArgument)
	}

	title, err := normalizeTitle(req.Title)
	if err != nil {
		return ports.Goal{}, err
	}
	req.Title = title

	description, err := normalizeDescription(req.Description)
	if err != nil {
		return ports.Goal{}, err
	}
	req.Description = description

	if req.Reminder {
		if req.RemindAt == nil {
			return ports.Goal{}, fmt.Errorf("remind_at is required when reminder is enabled: %w", core_errors.ErrInvalidArgument)
		}
		if !req.RemindAt.After(time.Now()) {
			return ports.Goal{}, fmt.Errorf("remind_at must be in the future: %w", core_errors.ErrInvalidArgument)
		}
	} else {
		req.RemindAt = nil
	}

	return s.client.CreateGoal(ctx, req)
}

func (s *GoalService) GetGoal(ctx context.Context, id int64) (ports.Goal, error) {
	ctx, span := tracing.StartSpan(ctx, "goal.get_goal")
	defer span.End()

	if id <= 0 {
		return ports.Goal{}, fmt.Errorf("invalid goal id: %w", core_errors.ErrInvalidArgument)
	}

	return s.client.GetGoal(ctx, id)
}

func (s *GoalService) ListGoals(ctx context.Context) (ports.ListGoalsResponse, error) {
	goals, err := s.client.ListGoals(ctx)
	if err != nil {
		return ports.ListGoalsResponse{}, err
	}

	return ports.ListGoalsResponse{Goals: goals}, nil
}

func (s *GoalService) UpdateGoal(
	ctx context.Context,
	id int64,
	req ports.UpdateGoalRequest,
) (ports.Goal, error) {
	ctx, span := tracing.StartSpan(ctx, "goal.update_goal")
	defer span.End()

	if id <= 0 {
		return ports.Goal{}, fmt.Errorf("invalid goal id: %w", core_errors.ErrInvalidArgument)
	}

	if req.Title == nil &&
		req.Description == nil &&
		req.Completed == nil &&
		req.Reminder == nil &&
		req.RemindAt == nil {
		return ports.Goal{}, fmt.Errorf("no fields to update: %w", core_errors.ErrInvalidArgument)
	}

	if req.Title != nil {
		title, err := normalizeTitle(*req.Title)
		if err != nil {
			return ports.Goal{}, err
		}
		req.Title = &title
	}

	if req.Description != nil {
		description, err := normalizeDescription(req.Description)
		if err != nil {
			return ports.Goal{}, err
		}
		// Пустая строка передаётся в goal, чтобы очистить описание.
		if description == nil {
			empty := ""
			req.Description = &empty
		} else {
			req.Description = description
		}
	}

	if req.Reminder != nil && !*req.Reminder {
		req.RemindAt = nil
	}

	if req.RemindAt != nil && !req.RemindAt.After(time.Now()) {
		return ports.Goal{}, fmt.Errorf("remind_at must be in the future: %w", core_errors.ErrInvalidArgument)
	}

	return s.client.UpdateGoal(ctx, id, req)
}

func (s *GoalService) DeleteGoal(ctx context.Context, id int64) error {
	ctx, span := tracing.StartSpan(ctx, "goal.delete_goal")
	defer span.End()

	if id <= 0 {
		return fmt.Errorf("invalid goal id: %w", core_errors.ErrInvalidArgument)
	}

	return s.client.DeleteGoal(ctx, id)
}

func (s *GoalService) GetTelegramChatID(ctx context.Context) (*int64, error) {
	return s.client.GetTelegramChatID(ctx)
}

func (s *GoalService) SetTelegramChatID(
	ctx context.Context,
	req ports.SetTelegramChatRequest,
) (*int64, error) {
	ctx, span := tracing.StartSpan(ctx, "goal.set_telegram_chat_id")
	defer span.End()

	if req.TelegramChatID != nil && *req.TelegramChatID <= 0 {
		return nil, fmt.Errorf("telegram_chat_id must be positive: %w", core_errors.ErrInvalidArgument)
	}

	return s.client.SetTelegramChatID(ctx, req.TelegramChatID)
}

func (s *GoalService) RequestTelegramVerification(
	ctx context.Context,
	req ports.TelegramVerificationRequest,
) (ports.TelegramVerification, error) {
	ctx, span := tracing.StartSpan(ctx, "goal.request_telegram_verification")
	defer span.End()

	if req.TelegramID <= 0 {
		return ports.TelegramVerification{}, fmt.Errorf(
			"telegram_id must be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	return s.client.RequestTelegramVerification(ctx, req.TelegramID)
}

func normalizeTitle(raw string) (string, error) {
	title := strings.TrimSpace(raw)
	length := utf8.RuneCountInString(title)
	if length < 1 || length > 100 {
		return "", fmt.Errorf("title must contain from 1 to 100 characters: %w", core_errors.ErrInvalidArgument)
	}

	return title, nil
}

func normalizeDescription(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}

	description := strings.TrimSpace(*raw)
	if utf8.RuneCountInString(description) > 2500 {
		return nil, fmt.Errorf("description must not exceed 2500 characters: %w", core_errors.ErrInvalidArgument)
	}
	if description == "" {
		return nil, nil
	}

	return &description, nil
}
