package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	platform_err "github.com/qury53/GC_learn/platform/errors"
)

func (r *GoalRepository) SetTelegramChatID(
	ctx context.Context,
	userID int64,
	chatID *int64,
) (*int64, error) {
	const query = `
		UPDATE zapiski.users
		SET telegram_chat_id = $1,
			updated_at = now(),
			version = version + 1
		WHERE id = $2
		RETURNING telegram_chat_id;
	`

	var saved *int64
	if err := r.pool.QueryRow(ctx, query, chatID, userID).Scan(&saved); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("user not found: %w", platform_err.ErrNotFound)
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, fmt.Errorf(
				"telegram chat id already linked to another user: %w",
				platform_err.ErrConflict,
			)
		}

		return nil, fmt.Errorf("set telegram chat id: %w", err)
	}

	return saved, nil
}
