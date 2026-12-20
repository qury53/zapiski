package core_errors

import (
	"errors"

	platform_errors "github.com/qury53/GC_learn/platform/errors"
)

var (
	ErrInvalidArgument = platform_errors.ErrInvalidArgument
	ErrUnauthorized    = platform_errors.ErrUnauthorized
	ErrNotFound        = platform_errors.ErrNotFound

	ErrAborted             = errors.New("aborted")
	ErrUnprocessableEntity = errors.New("unprocessable entity")
	ErrTooMantRequest      = errors.New("too many request")
	ErrUndefinedError      = errors.New("error undefined")

	InsufficientBalance    = errors.New("insufficient balance")
	ErrInternalServerError = errors.New("internal server error")
)
