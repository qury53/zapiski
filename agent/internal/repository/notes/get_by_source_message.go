package notes_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

// GetBySourceMessage возвращает конспект, сохранённый из указанного сообщения.
func (r *NoteRepository) GetBySourceMessage(
	ctx context.Context,
	userID int64,
	sourceMessageID int64,
) (domain.Note, error) {
	const query = `
		SELECT ` + noteColumns + `
		FROM zapiski.notes
		WHERE user_id = $1
		  AND source_message_id = $2
		  AND deleted_at IS NULL
	`

	var noteModel NoteModel

	err := r.pool.QueryRow(ctx, query, userID, sourceMessageID).Scan(
		&noteModel.ID,
		&noteModel.Version,
		&noteModel.UserID,
		&noteModel.ChatID,
		&noteModel.SourceMessageID,
		&noteModel.Source,
		&noteModel.Title,
		&noteModel.Content,
		&noteModel.CreatedAt,
		&noteModel.UpdatedAt,
		&noteModel.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Note{}, fmt.Errorf("note not found: %w", core_errors.ErrNotFound)
		}

		return domain.Note{}, fmt.Errorf("get note by source message: %w", err)
	}

	return modelToDomain(noteModel), nil
}
