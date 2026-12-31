package domain

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/qury53/GC_learn/platform/errors"
	"github.com/qury53/GC_learn/platform/types"
)

type VerificationStatus int32

const (
	StatusUnknown             VerificationStatus = iota // 0 — обязательный нулевой вариант
	StatusActive                                        // 1
	StatusPendingVerification                           // 2
	StatusBlocked                                       // 3
)

type UserProfile struct {
	ID           int64
	Version      int64
	Username     string
	Email        string
	State        VerificationStatus
	CreatedAt    time.Time
	Subscription *time.Time
}

type UserPatch struct {
	Username types.Nullable[string]
	Email    types.Nullable[string]
}

func (u *UserProfile) ApplyPatch(patch UserPatch) {
	tmp := *u

	if patch.Username.Set {
		tmp.Username = *patch.Username.Value
	}

	if patch.Email.Set {
		tmp.Email = *patch.Email.Value
	}

	*u = tmp
}

func (u *UserProfile) Validate() error {
	userLen := utf8.RuneCountInString(u.Username)
	if userLen < 3 || userLen > 32 {
		return fmt.Errorf(
			"username has to be between 3 and 32: %w",
			errors.ErrInvalidArgument,
		)
	}

	if !types.IsValidEmail(u.Email) {
		return fmt.Errorf(
			"email has to be valid: %w",
			errors.ErrInvalidArgument,
		)
	}

	return nil
}
