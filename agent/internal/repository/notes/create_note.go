package notes_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

func (r *NoteRepository) CreateNote(
	ctx context.Context,
	note domain.Note,
) (domain.Note, error) {
	const query = `
	INSERT INTO zapiski.notes (
		title,
		content,
		chat_id,
		source_message_id,
		source,
		user_id
	)
	VALUES ($1, $2, $3, $4, $5, $6)
	ON CONFLICT (user_id, source_message_id)
		WHERE source_message_id IS NOT NULL AND deleted_at IS NULL
	DO NOTHING
	RETURNING ` + noteColumns

	row := r.pool.QueryRow(
		ctx,
		query,
		note.Title,
		note.Content,
		note.ChatID,
		note.SourceMessageID,
		sourceToModel(note.Source),
		note.UserID,
	)

	var noteModel NoteModel

	err := row.Scan(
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
			// Конспект уже сохранён из этого сообщения — возвращаем существующий.
			if note.SourceMessageID == nil {
				return domain.Note{}, fmt.Errorf("create note: no rows returned")
			}

			return r.GetBySourceMessage(ctx, note.UserID, *note.SourceMessageID)
		}

		return domain.Note{}, fmt.Errorf("create note: scan error: %w", err)
	}

	return modelToDomain(noteModel), nil
}
