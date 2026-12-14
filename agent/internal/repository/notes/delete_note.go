package notes_repository

import (
	"context"
	"fmt"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (r *NoteRepository) DeleteNote(
	ctx context.Context,
	id int64,
	userID int64,
	version *int64,
) error {
	const query = `
		UPDATE zapiski.notes
		SET deleted_at = now(),
		    updated_at = now(),
		    version    = version + 1
		WHERE id = $1
		  AND user_id = $2
		  AND deleted_at IS NULL
		  AND ($3::bigint IS NULL OR version = $3)
	`

	tag, err := r.pool.Exec(ctx, query, id, userID, version)
	if err != nil {
		return fmt.Errorf("delete note: %w", err)
	}

	if tag.RowsAffected() == 0 {
		if version == nil {
			return fmt.Errorf("delete note: %w", core_errors.ErrNotFound)
		}

		return r.classifyWriteMiss(ctx, "delete note", id, userID)
	}

	return nil
}
