package chat_postgres_repository

import (
	"context"
	"fmt"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (r *ChatRepository) DeleteChat(
	ctx context.Context,
	chatID int,
	userID int,
) error {
	const query = `
		UPDATE zapiski.chats
		SET deleted_at = now(),
		    updated_at = now(),
		    version = version + 1
		WHERE id = $1
		  AND user_id = $2
		  AND deleted_at IS NULL
	`

	cmdTag, err := r.pool.Exec(ctx, query, chatID, userID)
	if err != nil {
		return fmt.Errorf("delete chat: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("delete chat: chat not found: %w", core_errors.ErrNotFound)
	}

	return nil
}
