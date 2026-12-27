package user

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	core_errors "github.com/qury53/GC_learn/api/internal/core/errors"
	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/logger"
	"github.com/qury53/GC_learn/platform/tracing"
)

type UserService struct {
	client ports.UserClient
	log    *logger.Logger
}

func NewUserService(client ports.UserClient, log *logger.Logger) *UserService {
	return &UserService{client: client, log: log}
}

func (s *UserService) GetProfile(ctx context.Context) (resp ports.UserProfile, err error) {
	ctx, span := tracing.StartSpan(ctx, "user.call_get_profile")
	defer func() { tracing.EndSpan(span, err) }()

	return s.client.GetProfile(ctx)
}

func (s *UserService) UpdateProfile(
	ctx context.Context,
	req ports.UpdateProfileRequest,
) (resp ports.UserProfile, err error) {
	ctx, span := tracing.StartSpan(ctx, "user.call_update_profile")
	defer func() { tracing.EndSpan(span, err) }()

	if req.Username == nil {
		return ports.UserProfile{}, fmt.Errorf("username is required: %w", core_errors.ErrInvalidArgument)
	}

	username := strings.TrimSpace(*req.Username)
	length := utf8.RuneCountInString(username)
	if length < 3 || length > 32 {
		return ports.UserProfile{}, fmt.Errorf(
			"username must contain from 3 to 32 characters: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	req.Username = &username
	return s.client.UpdateProfile(ctx, req)
}
