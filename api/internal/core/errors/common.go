package core_errors

import (
	platform_errors "github.com/qury53/GC_learn/platform/errors"
)

var (
	ErrNotFound        = platform_errors.ErrNotFound
	ErrInvalidArgument = platform_errors.ErrInvalidArgument
	ErrConflict        = platform_errors.ErrConflict
	ErrUnauthorized    = platform_errors.ErrUnauthorized
)
