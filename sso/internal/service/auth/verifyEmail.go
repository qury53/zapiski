package auth_service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/qury53/GC_learn/sso/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/sso/internal/core/errors"
	sso_metrics "github.com/qury53/GC_learn/sso/internal/core/metrics"
)

const (
	maxAttempts = 3
)
const (
	resOK       int64 = 1
	resWrong    int64 = 0
	resNotFound int64 = -1
	resLocked   int64 = -2
)

func (s *AuthService) VerifyEmail(
	ctx context.Context,
	email string,
	code string,
) (status domain.VerificationStatus, err error) {
	reason := sso_metrics.ReasonInternalError
	defer func() {
		if s.metrics == nil {
			return
		}

		if err == nil {
			s.metrics.IncVerificationSuccess()
			return
		}

		s.metrics.IncVerificationFailure(reason)
	}()

	email = normalizeEmail(email)

	res, err := verifyEmailScript.Run(ctx, s.cacheClient,
		[]string{s.verificationCacheKey(email), s.verificationCodeAttemptsCacheKey(email)},
		s.encryptor.HashToken(code),
		maxAttempts,
		verificationCodeTTL.Milliseconds(),
	).Int64()
	if err != nil {
		s.log.ErrorContext(ctx, "verify: script failed", slog.String("error", err.Error()))
		return domain.StatusUnknown, fmt.Errorf("verify script: %w", err) // 500, не 401
	}

	switch res {
	case resOK:
		if err := s.userRepository.ActivateUser(ctx, email); err != nil {
			s.log.ErrorContext(ctx, "verify: activate failed", slog.String("error", err.Error()))
			if errors.Is(err, core_errors.ErrNotFound) {
				reason = sso_metrics.ReasonUserNotFound
			}
			return domain.StatusUnknown, fmt.Errorf("activate user: %w", err)
		}
		return domain.StatusActive, nil

	case resWrong:
		reason = sso_metrics.ReasonInvalidCode
		return domain.StatusUnknown, core_errors.ErrUnauthorized

	case resLocked:
		reason = sso_metrics.ReasonInvalidCode
		return domain.StatusUnknown, core_errors.ErrTooManyRequest

	default: // resNotFound
		reason = sso_metrics.ReasonCodeExpired
		return domain.StatusUnknown, core_errors.ErrUnauthorized
	}
}
