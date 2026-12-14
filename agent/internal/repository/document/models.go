package document_repository

import (
	"fmt"
	"time"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

const documentColumns = `
	id,
	user_id,
	filename,
	mime_type,
	size_bytes,
	COALESCE(extracted_text, '') AS extracted_text,
	status::text AS status,
	error,
	created_at,
	updated_at,
	deleted_at
`

type DocumentModel struct {
	ID            int64
	UserID        int64
	Filename      string
	MimeType      string
	SizeBytes     int64
	ExtractedText string
	Status        string
	Error         *string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     *time.Time
}

func modelToDomain(model DocumentModel) domain.Document {
	return domain.Document{
		ID:            model.ID,
		UserID:        model.UserID,
		Filename:      model.Filename,
		MimeType:      model.MimeType,
		SizeBytes:     model.SizeBytes,
		ExtractedText: model.ExtractedText,
		Status:        documentStatusToDomain(model.Status),
		Error:         model.Error,
		CreatedAt:     model.CreatedAt,
		UpdatedAt:     model.UpdatedAt,
		DeletedAt:     model.DeletedAt,
	}
}

func documentStatusToModel(status domain.DocumentStatus) (string, error) {
	switch status {
	case domain.DocumentStatusPending:
		return "pending", nil
	case domain.DocumentStatusReady:
		return "ready", nil
	case domain.DocumentStatusFailed:
		return "failed", nil
	default:
		return "", fmt.Errorf(
			"unknown document status %d: %w",
			status,
			core_errors.ErrInvalidArgument,
		)
	}
}

func documentStatusToDomain(status string) domain.DocumentStatus {
	switch status {
	case "pending":
		return domain.DocumentStatusPending
	case "ready":
		return domain.DocumentStatusReady
	case "failed":
		return domain.DocumentStatusFailed
	default:
		return domain.DocumentStatusUnspecified
	}
}
