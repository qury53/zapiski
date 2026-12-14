package document_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (r *DocumentRepository) GetDocument(
	ctx context.Context,
	id int64,
	userID int64,
) (domain.Document, error) {
	const query = `SELECT ` + documentColumns + ` FROM zapiski.documents
	WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`

	row := r.pool.QueryRow(ctx, query, id, userID)

	var model DocumentModel
	if err := row.Scan(
		&model.ID,
		&model.UserID,
		&model.Filename,
		&model.MimeType,
		&model.SizeBytes,
		&model.ExtractedText,
		&model.Status,
		&model.Error,
		&model.CreatedAt,
		&model.UpdatedAt,
		&model.DeletedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Document{}, fmt.Errorf(
				"document not found: %w",
				core_errors.ErrNotFound,
			)
		}

		return domain.Document{}, fmt.Errorf("scan error: %w", err)
	}

	return modelToDomain(model), nil
}
