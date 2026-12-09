package document_repository

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (r *DocumentRepository) SaveDocument(
	ctx context.Context,
	document domain.Document,
) (domain.Document, error) {
	if document.UserID <= 0 {
		return domain.Document{}, fmt.Errorf(
			"save document: userID must be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	status, err := documentStatusToModel(document.Status)
	if err != nil {
		return domain.Document{}, fmt.Errorf("save document: %w", err)
	}

	const query = `
		INSERT INTO zapiski.documents (
			user_id,
			filename,
			mime_type,
			size_bytes,
			extracted_text,
			status,
			error
		)
		VALUES ($1, $2, $3, $4, NULLIF($5::text, ''), $6::zapiski.document_status, $7)
		RETURNING ` + documentColumns

	var model DocumentModel

	err = r.pool.QueryRow(
		ctx,
		query,
		document.UserID,
		document.Filename,
		document.MimeType,
		document.SizeBytes,
		document.ExtractedText,
		status,
		document.Error,
	).Scan(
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
	)
	if err != nil {
		return domain.Document{}, fmt.Errorf("save document: scan error: %w", err)
	}

	return modelToDomain(model), nil
}
