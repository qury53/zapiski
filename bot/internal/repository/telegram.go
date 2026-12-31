package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	pgx_pool "github.com/qury53/GC_learn/platform/postgres"
)

var (
	ErrInvalidCode           = errors.New("invalid telegram verification code")
	ErrCodeExpired           = errors.New("telegram verification code expired")
	ErrTelegramAlreadyLinked = errors.New("telegram account already linked")
	ErrTelegramNotLinked     = errors.New("telegram account is not linked")
)

type TelegramRepository struct {
	pool *pgx_pool.Pool
}

func NewTelegramRepository(pool *pgx_pool.Pool) *TelegramRepository {
	return &TelegramRepository{pool: pool}
}

// GetUserIDByTelegramID находит пользователя по привязанному Telegram ID.
func (r *TelegramRepository) GetUserIDByTelegramID(
	ctx context.Context,
	telegramID int64,
) (int64, error) {
	var userID int64

	err := r.pool.QueryRow(
		ctx,
		`
			SELECT id
			FROM zapiski.users
			WHERE telegram_chat_id = $1;
		`,
		telegramID,
	).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrTelegramNotLinked
		}

		return 0, fmt.Errorf("find user by telegram id: %w", err)
	}

	return userID, nil
}

// ConfirmTelegramCode подтверждает код из личного кабинета и привязывает
// Telegram-чат к пользователю. Код должен принадлежать тому же Telegram ID,
// от которого пришло сообщение.
func (r *TelegramRepository) ConfirmTelegramCode(
	ctx context.Context,
	telegramID int64,
	chatID int64,
	code string,
) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin telegram verification tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var (
		verificationID int64
		userID         int64
		expiresAt      time.Time
	)

	err = tx.QueryRow(
		ctx,
		`
			SELECT id, user_id, expires_at
			FROM zapiski.telegram_verifications
			WHERE telegram_id = $1
				AND code = $2
				AND confirmed_at IS NULL
			ORDER BY created_at DESC
			LIMIT 1
			FOR UPDATE;
		`,
		telegramID,
		code,
	).Scan(&verificationID, &userID, &expiresAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalidCode
		}

		return fmt.Errorf("find telegram verification: %w", err)
	}

	if !expiresAt.After(time.Now()) {
		return ErrCodeExpired
	}

	result, err := tx.Exec(
		ctx,
		`
			UPDATE zapiski.users
			SET telegram_chat_id = $1,
				updated_at = now(),
				version = version + 1
			WHERE id = $2;
		`,
		chatID,
		userID,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrTelegramAlreadyLinked
		}

		return fmt.Errorf("link telegram chat to user: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrInvalidCode
	}

	if _, err = tx.Exec(
		ctx,
		`
			UPDATE zapiski.telegram_verifications
			SET confirmed_at = now()
			WHERE id = $1;
		`,
		verificationID,
	); err != nil {
		return fmt.Errorf("mark telegram verification confirmed: %w", err)
	}

	if _, err = tx.Exec(
		ctx,
		`
			UPDATE zapiski.telegram_verifications
			SET expires_at = now()
			WHERE user_id = $1
				AND confirmed_at IS NULL;
		`,
		userID,
	); err != nil {
		return fmt.Errorf("invalidate pending telegram verifications: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit telegram verification tx: %w", err)
	}

	return nil
}
