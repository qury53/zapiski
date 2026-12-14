package document_repository

import (
	"context"
	"fmt"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (r *DocumentRepository) DeleteDocument(
	ctx context.Context,
	id int64,
	userID int64,
) error {
	const query = `
		UPDATE zapiski.documents
		SET deleted_at = now(),
		    updated_at = now()
		WHERE id = $1
		  AND user_id = $2
		  AND deleted_at IS NULL
	`

	cmdTag, err := r.pool.Exec(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("delete document: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("delete document: %w", core_errors.ErrNotFound)
	}

	return nil
}
