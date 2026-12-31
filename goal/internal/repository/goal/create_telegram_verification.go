package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/qury53/GC_learn/goal/internal/domain"
	platform_err "github.com/qury53/GC_learn/platform/errors"
)

func (r *GoalRepository) CreateTelegramVerification(
	ctx context.Context,
	userID int64,
	telegramID int64,
	code string,
	expiresAt time.Time,
) (domain.TelegramVerification, error) {
	const query = `
		WITH invalidated AS (
			DELETE FROM zapiski.telegram_verifications
			WHERE user_id = $1
				AND confirmed_at IS NULL
		)
		INSERT INTO zapiski.telegram_verifications (
			user_id,
			telegram_id,
			code,
			expires_at
		)
		VALUES ($1, $2, $3, $4)
		RETURNING code, expires_at;
	`

	var verification domain.TelegramVerification
	if err := r.pool.QueryRow(
		ctx,
		query,
		userID,
		telegramID,
		code,
		expiresAt,
	).Scan(&verification.Code, &verification.ExpiresAt); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23503":
				return domain.TelegramVerification{}, fmt.Errorf(
					"user not found: %w",
					platform_err.ErrNotFound,
				)
			case "23514":
				return domain.TelegramVerification{}, fmt.Errorf(
					"invalid telegram verification data: %w",
					platform_err.ErrInvalidArgument,
				)
			}
		}

		return domain.TelegramVerification{}, fmt.Errorf(
			"create telegram verification: %w",
			err,
		)
	}

	return verification, nil
}
