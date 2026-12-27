package document_repository

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

// AttachChatDocuments прикрепляет документы к чату. Документы должны
// принадлежать пользователю и не быть удалёнными.
func (r *DocumentRepository) AttachChatDocuments(
	ctx context.Context,
	chatID int64,
	userID int64,
	documentIDs []int64,
) error {
	if len(documentIDs) == 0 {
		return nil
	}

	const query = `
		INSERT INTO zapiski.chat_documents (chat_id, document_id)
		SELECT $1, d.id
		FROM zapiski.documents AS d
		WHERE d.id = ANY($2::bigint[])
		  AND d.user_id = $3
		  AND d.deleted_at IS NULL
		ON CONFLICT (chat_id, document_id) DO NOTHING
	`

	if _, err := r.pool.Exec(ctx, query, chatID, documentIDs, userID); err != nil {
		return fmt.Errorf("attach chat documents: %w", err)
	}

	return nil
}

// GetChatDocuments возвращает документы, прикреплённые к чату.
func (r *DocumentRepository) GetChatDocuments(
	ctx context.Context,
	chatID int64,
	userID int64,
) ([]domain.Document, error) {
	query := `
		SELECT ` + documentColumnsPrefixed("d") + `
		FROM zapiski.chat_documents AS cd
		JOIN zapiski.documents AS d ON d.id = cd.document_id
		WHERE cd.chat_id = $1
		  AND d.user_id = $2
		  AND d.deleted_at IS NULL
		ORDER BY cd.created_at ASC, d.id ASC
	`

	rows, err := r.pool.Query(ctx, query, chatID, userID)
	if err != nil {
		return nil, fmt.Errorf("get chat documents: query error: %w", err)
	}
	defer rows.Close()

	documents := make([]domain.Document, 0)
	for rows.Next() {
		var model DocumentModel
		if err := rows.Scan(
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
			return nil, fmt.Errorf("get chat documents: scan error: %w", err)
		}

		documents = append(documents, modelToDomain(model))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get chat documents: rows error: %w", err)
	}

	return documents, nil
}

func documentColumnsPrefixed(alias string) string {
	return fmt.Sprintf(`
		%s.id,
		%s.user_id,
		%s.filename,
		%s.mime_type,
		%s.size_bytes,
		COALESCE(%s.extracted_text, '') AS extracted_text,
		%s.status::text AS status,
		%s.error,
		%s.created_at,
		%s.updated_at,
		%s.deleted_at
	`, alias, alias, alias, alias, alias, alias, alias, alias, alias, alias, alias)
}
