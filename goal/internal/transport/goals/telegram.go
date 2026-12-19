package transport

import (
	"context"

	goalv1 "shared/pkg/proto/goal/v1"

	"github.com/qury53/GC_learn/platform/auth"
	"github.com/qury53/GC_learn/platform/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *GoalTransport) GetTelegramChatID(
	ctx context.Context,
	_ *goalv1.GetTelegramChatIDRequest,
) (*goalv1.GetTelegramChatIDResponse, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	chatID, err := t.goalService.GetTelegramChatID(ctx, userID)
	if err != nil {
		return nil, errors.ToGRPCError(err)
	}

	return &goalv1.GetTelegramChatIDResponse{TelegramChatId: chatID}, nil
}

func (t *GoalTransport) SetTelegramChatID(
	ctx context.Context,
	req *goalv1.SetTelegramChatIDRequest,
) (*goalv1.SetTelegramChatIDResponse, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	chatID, err := t.goalService.SetTelegramChatID(ctx, userID, req.TelegramChatId)
	if err != nil {
		return nil, errors.ToGRPCError(err)
	}

	return &goalv1.SetTelegramChatIDResponse{TelegramChatId: chatID}, nil
}
