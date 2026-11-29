package notes_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (r *NoteRepository) GetNote(
	ctx context.Context,
	id int64,
	userID int64,
) (domain.Note, error) {
	const query = `SELECT ` + noteColumns + ` FROM zapiski.notes WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`
	row := r.pool.QueryRow(ctx, query, id, userID)

	var noteModel NoteModel

	if err := row.Scan(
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
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Note{}, fmt.Errorf("get note repository: %w", core_errors.ErrNotFound)
		}

		return domain.Note{}, fmt.Errorf("get note repository scan error: %w", err)
	}

	return modelToDomain(noteModel), nil
}
