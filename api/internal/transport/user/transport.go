package user

import (
	"context"

	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/logger"
)

type UserService interface {
	GetProfile(ctx context.Context) (ports.UserProfile, error)
	UpdateProfile(ctx context.Context, req ports.UpdateProfileRequest) (ports.UserProfile, error)
}

type UserTransport struct {
	service UserService
	log     *logger.Logger
}

func NewUserTransport(service UserService, log *logger.Logger) *UserTransport {
	return &UserTransport{service: service, log: log}
}
