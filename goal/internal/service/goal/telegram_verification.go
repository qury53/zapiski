package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"time"

	"github.com/qury53/GC_learn/goal/internal/domain"
	"github.com/qury53/GC_learn/platform/errors"
)

const telegramVerificationCodeTTL = 10 * time.Minute

func (s *GoalService) RequestTelegramVerification(
	ctx context.Context,
	userID int64,
	telegramID int64,
) (domain.TelegramVerification, error) {
	if userID < 1 {
		return domain.TelegramVerification{}, fmt.Errorf(
			"userID has to be positive: %w",
			errors.ErrInvalidArgument,
		)
	}

	if telegramID < 1 {
		return domain.TelegramVerification{}, fmt.Errorf(
			"telegram id has to be positive: %w",
			errors.ErrInvalidArgument,
		)
	}

	code, err := generateTelegramVerificationCode()
	if err != nil {
		return domain.TelegramVerification{}, fmt.Errorf(
			"generate telegram verification code: %w",
			err,
		)
	}

	expiresAt := time.Now().UTC().Add(telegramVerificationCodeTTL)

	verification, err := s.goalRepository.CreateTelegramVerification(
		ctx,
		userID,
		telegramID,
		code,
		expiresAt,
	)
	if err != nil {
		return domain.TelegramVerification{}, fmt.Errorf(
			"request telegram verification: %w",
			err,
		)
	}

	return verification, nil
}

func generateTelegramVerificationCode() (string, error) {
	const (
		codeModulo = 1_000_000
		codeFormat = "%06d"
	)

	n, err := rand.Int(rand.Reader, big.NewInt(codeModulo))
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(codeFormat, n.Int64()), nil
}
