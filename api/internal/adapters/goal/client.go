package goal

import (
	"context"
	"fmt"
	"time"

	goalv1 "shared/pkg/proto/goal/v1"

	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/logger"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type GoalClient struct {
	client goalv1.GoalServiceClient
	log    *logger.Logger
}

func NewGoalClient(client goalv1.GoalServiceClient, log *logger.Logger) *GoalClient {
	return &GoalClient{client: client, log: log}
}

func (c *GoalClient) CreateGoal(
	ctx context.Context,
	req ports.CreateGoalRequest,
) (ports.Goal, error) {
	pbRequest := &goalv1.CreateGoalRequest{
		ParentId:    req.ParentID,
		Title:       req.Title,
		Description: req.Description,
		Completed:   req.Completed,
		Reminder:    req.Reminder,
	}
	if req.RemindAt != nil {
		pbRequest.RemindAt = timestamppb.New(*req.RemindAt)
	}

	response, err := c.client.CreateGoal(ctx, pbRequest)
	if err != nil {
		return ports.Goal{}, fmt.Errorf("create goal: %w", err)
	}

	return fromProtoGoal(response.GetGoal()), nil
}

func (c *GoalClient) GetGoal(ctx context.Context, id int64) (ports.Goal, error) {
	response, err := c.client.GetGoal(ctx, &goalv1.GetGoalRequest{Id: id})
	if err != nil {
		return ports.Goal{}, fmt.Errorf("get goal: %w", err)
	}

	return fromProtoGoal(response.GetGoal()), nil
}

func (c *GoalClient) ListGoals(ctx context.Context) ([]ports.Goal, error) {
	response, err := c.client.GetGoals(ctx, &goalv1.GetGoalsRequest{})
	if err != nil {
		return nil, fmt.Errorf("list goals: %w", err)
	}

	goals := make([]ports.Goal, 0, len(response.GetGoals()))
	for _, item := range response.GetGoals() {
		if item == nil {
			continue
		}
		goals = append(goals, fromProtoGoal(item))
	}

	return goals, nil
}

func (c *GoalClient) UpdateGoal(
	ctx context.Context,
	id int64,
	req ports.UpdateGoalRequest,
) (ports.Goal, error) {
	pbRequest := &goalv1.PatchGoalRequest{
		Id:          id,
		Title:       req.Title,
		Description: req.Description,
		Completed:   req.Completed,
		Reminder:    req.Reminder,
	}
	if req.RemindAt != nil {
		pbRequest.RemindAt = timestamppb.New(*req.RemindAt)
	}

	response, err := c.client.PatchGoal(ctx, pbRequest)
	if err != nil {
		return ports.Goal{}, fmt.Errorf("update goal: %w", err)
	}

	return fromProtoGoal(response.GetGoal()), nil
}

func (c *GoalClient) DeleteGoal(ctx context.Context, id int64) error {
	if _, err := c.client.DeleteGoal(ctx, &goalv1.DeleteGoalRequest{Id: id}); err != nil {
		return fmt.Errorf("delete goal: %w", err)
	}

	return nil
}

func (c *GoalClient) GetTelegramChatID(ctx context.Context) (*int64, error) {
	response, err := c.client.GetTelegramChatID(ctx, &goalv1.GetTelegramChatIDRequest{})
	if err != nil {
		return nil, fmt.Errorf("get telegram chat id: %w", err)
	}

	return cloneInt64Ptr(response.TelegramChatId), nil
}

func (c *GoalClient) SetTelegramChatID(ctx context.Context, chatID *int64) (*int64, error) {
	response, err := c.client.SetTelegramChatID(ctx, &goalv1.SetTelegramChatIDRequest{
		TelegramChatId: chatID,
	})
	if err != nil {
		return nil, fmt.Errorf("set telegram chat id: %w", err)
	}

	return cloneInt64Ptr(response.TelegramChatId), nil
}

func (c *GoalClient) RequestTelegramVerification(
	ctx context.Context,
	telegramID int64,
) (ports.TelegramVerification, error) {
	response, err := c.client.RequestTelegramVerification(
		ctx,
		&goalv1.RequestTelegramVerificationRequest{
			TelegramId: telegramID,
		},
	)
	if err != nil {
		return ports.TelegramVerification{}, fmt.Errorf(
			"request telegram verification: %w",
			err,
		)
	}

	var expiresAt time.Time
	if response.GetExpiresAt() != nil {
		expiresAt = response.GetExpiresAt().AsTime()
	}

	return ports.TelegramVerification{
		Code:      response.GetCode(),
		ExpiresAt: expiresAt,
	}, nil
}

func cloneInt64Ptr(value *int64) *int64 {
	if value == nil {
		return nil
	}

	result := *value
	return &result
}
