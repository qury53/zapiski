package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	platform_err "github.com/qury53/GC_learn/platform/errors"
)

func (r *GoalRepository) GetTelegramChatID(
	ctx context.Context,
	userID int64,
) (*int64, error) {
	const query = `
		SELECT telegram_chat_id
		FROM zapiski.users
		WHERE id = $1;
	`

	var chatID *int64
	if err := r.pool.QueryRow(ctx, query, userID).Scan(&chatID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("user not found: %w", platform_err.ErrNotFound)
		}

		return nil, fmt.Errorf("get telegram chat id: %w", err)
	}

	return chatID, nil
}
