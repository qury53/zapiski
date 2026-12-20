package core_errors

import (
	"errors"

	platform_errors "github.com/qury53/GC_learn/platform/errors"
)

var (
	ErrConflict        = platform_errors.ErrConflict
	ErrInvalidArgument = platform_errors.ErrInvalidArgument
	ErrNotFound        = platform_errors.ErrNotFound
	ErrUnauthorized    = platform_errors.ErrUnauthorized

	ErrTooManyRequest     = errors.New("too many requests")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrForbidden          = errors.New("forbidden")

	ErrSessionRevoked = errors.New("session revoked")
	ErrSessionExpired = errors.New("session expired")

	ErrTokenExpired = errors.New("token expired")

	ErrUnsupportedProvider = errors.New("unsupported provider")
)
