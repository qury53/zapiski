package auth_service

import (
	"context"
	"errors"
	"fmt"
	"net/netip"

	"github.com/qury53/GC_learn/sso/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/sso/internal/core/errors"
	sso_metrics "github.com/qury53/GC_learn/sso/internal/core/metrics"
)

func (s *AuthService) Login(
	ctx context.Context,
	username string,
	password string,
	userAgent *string,
	ipAddr *netip.Addr,
) (accessToken string, refreshToken string, userID int64, err error) {
	reason := sso_metrics.ReasonInternalError
	defer func() {
		if s.metrics == nil {
			return
		}

		if err == nil {
			s.metrics.IncLoginSuccess()
			return
		}

		s.metrics.IncLoginFailure(reason)
	}()

	user, err := s.userRepository.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, core_errors.ErrNotFound) {
			reason = sso_metrics.ReasonUserNotFound
		}

		return "", "", 0, fmt.Errorf(
			"service: get user by username: %w",
			err,
		)
	}

	if !user.CanAuthorize() {
		reason = loginRejectedReason(user.State)
		s.log.Debug("login rejected: user not authorized", "username", username, "state", user.State)
		return "", "", 0, core_errors.ErrInvalidCredentials
	}

	if err := s.encryptor.CompareHashAndPassword(
		user.Password,
		password,
	); err != nil {
		if errors.Is(err, core_errors.ErrInvalidCredentials) {
			reason = sso_metrics.ReasonInvalidCredentials
		}

		return "", "", 0, fmt.Errorf(
			"service: invalid credentials: %w",
			err,
		)
	}

	accessToken, refreshToken, userID, err = s.issueSession(ctx, user, userAgent, ipAddr)
	if err != nil {
		reason = sso_metrics.ReasonInternalError
	}

	return accessToken, refreshToken, userID, err
}

func loginRejectedReason(state domain.VerificationStatus) sso_metrics.AuthReason {
	switch state {
	case domain.StatusBlocked:
		return sso_metrics.ReasonUserBlocked
	case domain.StatusPendingVerification:
		return sso_metrics.ReasonNotVerified
	default:
		return sso_metrics.ReasonUserBlocked
	}
}
