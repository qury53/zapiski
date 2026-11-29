package notes_repository

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

const notesFilter = `
	WHERE user_id = $1
	  AND deleted_at IS NULL
	  AND ($2::text IS NULL OR source::text = $2)
	  AND ($3::bigint IS NULL OR chat_id = $3)
`

func (r *NoteRepository) ListNotes(
	ctx context.Context,
	userID int64,
	limit int,
	offset int,
	source *domain.NoteSource,
	chatID *int64,
) ([]domain.Note, int64, error) {
	var sourceParam *string
	if source != nil {
		value := sourceToModel(*source)
		sourceParam = &value
	}

	countQuery := `SELECT COUNT(*) FROM zapiski.notes ` + notesFilter

	var total int64
	if err := r.pool.QueryRow(ctx, countQuery, userID, sourceParam, chatID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("list notes: count error: %w", err)
	}

	listQuery := `
		SELECT ` + noteColumns + `
		FROM zapiski.notes ` + notesFilter + `
		ORDER BY created_at DESC, id DESC
		LIMIT $4 OFFSET $5
	`

	rows, err := r.pool.Query(ctx, listQuery, userID, sourceParam, chatID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list notes: query error: %w", err)
	}

	defer rows.Close()

	notes := make([]domain.Note, 0, limit)

	for rows.Next() {
		var noteModel NoteModel

		if err := rows.Scan(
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
			return nil, 0, fmt.Errorf("list notes: scan error: %w", err)
		}

		notes = append(notes, modelToDomain(noteModel))
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list notes: rows error: %w", err)
	}

	return notes, total, nil
}
