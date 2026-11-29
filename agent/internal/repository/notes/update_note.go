package notes_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

func (r *NoteRepository) UpdateNote(
	ctx context.Context,
	patch domain.NotePatch,
) (domain.Note, error) {
	const query = `
		UPDATE zapiski.notes
		SET title      = $3,
		    content    = $4,
		    version    = version + 1,
		    updated_at = now()
		WHERE id = $1
		  AND user_id = $2
		  AND deleted_at IS NULL
		  AND version = $5
		RETURNING ` + noteColumns

	var noteModel NoteModel

	err := r.pool.QueryRow(
		ctx,
		query,
		patch.ID,
		patch.UserID,
		patch.Title,
		patch.Content,
		patch.Version,
	).Scan(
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
			return domain.Note{}, r.classifyWriteMiss(ctx, "update note", patch.ID, patch.UserID)
		}

		return domain.Note{}, fmt.Errorf("update note: scan error: %w", err)
	}

	return modelToDomain(noteModel), nil
}
