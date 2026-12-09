package document_service

import (
	"context"
	"fmt"
	"strings"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	"github.com/qury53/GC_learn/platform/file"
)

func (s *DocumentService) UploadDocument(
	ctx context.Context,
	userID int64,
	documentUpload domain.UploadDocument,
) (domain.Document, error) {
	if userID <= 0 {
		return domain.Document{}, fmt.Errorf(
			"upload document: userID has to be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	documentUpload.Filename = strings.TrimSpace(documentUpload.Filename)
	documentUpload.MimeType = strings.TrimSpace(documentUpload.MimeType)

	if documentUpload.Filename == "" || len(documentUpload.Filename) > 255 {
		return domain.Document{}, fmt.Errorf(
			"upload document: invalid filename: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if documentUpload.MimeType == "" {
		return domain.Document{}, fmt.Errorf(
			"upload document: mime type is required: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if documentUpload.SizeBytes <= 0 {
		return domain.Document{}, fmt.Errorf(
			"upload document: document is empty: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if documentUpload.Reader == nil {
		return domain.Document{}, fmt.Errorf(
			"upload document: reader is required: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	// распарсить документ
	extractedText, err := file.ExtractText(ctx, documentUpload.Reader, documentUpload.SizeBytes)
	if err != nil {
		return domain.Document{}, fmt.Errorf(
			"failed to extract text from pdf, probably its scanned: %v: %w",
			err,
			core_errors.ErrInvalidArgument,
		)
	}

	document := domain.NewDocumentUninitialized(userID, documentUpload, extractedText)

	document, err = s.documentRepository.SaveDocument(ctx, document)
	if err != nil {
		return domain.Document{}, fmt.Errorf("upload document service: repository error: %w", err)
	}

	return document, nil
}
