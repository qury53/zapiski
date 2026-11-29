package notes_repository

import (
	"context"
	"fmt"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	pgx_pool "github.com/qury53/GC_learn/platform/postgres"
)

type NoteRepository struct {
	pool *pgx_pool.Pool
}

func NewNoteRepository(pool *pgx_pool.Pool) *NoteRepository {
	return &NoteRepository{
		pool: pool,
	}
}

// classifyWriteMiss различает случаи, когда UPDATE не затронул ни одной строки:
// конспект не существует (или чужой/удалён) либо версия не совпала.
func (r *NoteRepository) classifyWriteMiss(
	ctx context.Context,
	operation string,
	id int64,
	userID int64,
) error {
	const query = `
		SELECT EXISTS(
			SELECT 1
			FROM zapiski.notes
			WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
		)
	`

	var exists bool
	if err := r.pool.QueryRow(ctx, query, id, userID).Scan(&exists); err != nil {
		return fmt.Errorf("%s: check existence: %w", operation, err)
	}

	if exists {
		return fmt.Errorf("%s: version mismatch: %w", operation, core_errors.ErrAborted)
	}

	return fmt.Errorf("%s: %w", operation, core_errors.ErrNotFound)
}
