package message_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (r *MessageRepository) GetMessage(
	ctx context.Context,
	msgID int64,
) (domain.Message, error) {
	const query = `
	SELECT ` + messageColumns + ` FROM zapiski.messages WHERE id = $1`

	var messageModel MessageModel
	row := r.pool.QueryRow(ctx, query, msgID)
	if err := row.Scan(
		&messageModel.ID,
		&messageModel.ChatID,
		&messageModel.Role,
		&messageModel.Content,
		&messageModel.CreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Message{}, fmt.Errorf("GetMessage repository: %w", core_errors.ErrNotFound)
		}

		return domain.Message{}, fmt.Errorf("GetMessage repository: scan error: %w", err)
	}

	return modelToDomain(messageModel), nil
}
