package document_service

import (
	"context"
	"fmt"
	"strings"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	agent_metrics "github.com/qury53/GC_learn/agent/internal/core/metrics"
	"github.com/qury53/GC_learn/platform/file"
)

func (s *DocumentService) UploadDocument(
	ctx context.Context,
	userID int64,
	documentUpload domain.UploadDocument,
) (document domain.Document, err error) {
	reason := agent_metrics.ReasonInternalError
	sizeBytes := documentUpload.SizeBytes
	defer func() {
		if s.metrics == nil {
			return
		}

		if err == nil {
			s.metrics.DocumentUploadSuccess(sizeBytes)
			return
		}

		s.metrics.DocumentUploadFailure(reason)
	}()

	if userID <= 0 {
		reason = agent_metrics.ReasonInvalidInput
		return domain.Document{}, fmt.Errorf(
			"upload document: userID has to be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	documentUpload.Filename = strings.TrimSpace(documentUpload.Filename)
	documentUpload.MimeType = strings.TrimSpace(documentUpload.MimeType)

	if documentUpload.Filename == "" || len(documentUpload.Filename) > 255 {
		reason = agent_metrics.ReasonInvalidInput
		return domain.Document{}, fmt.Errorf(
			"upload document: invalid filename: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if documentUpload.MimeType == "" {
		reason = agent_metrics.ReasonInvalidInput
		return domain.Document{}, fmt.Errorf(
			"upload document: mime type is required: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if documentUpload.SizeBytes <= 0 {
		reason = agent_metrics.ReasonInvalidInput
		return domain.Document{}, fmt.Errorf(
			"upload document: document is empty: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	sizeBytes = documentUpload.SizeBytes

	if documentUpload.Reader == nil {
		reason = agent_metrics.ReasonInvalidInput
		return domain.Document{}, fmt.Errorf(
			"upload document: reader is required: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	// распарсить документ
	extractedText, err := file.ExtractText(ctx, documentUpload.Reader, documentUpload.SizeBytes)
	if err != nil {
		reason = agent_metrics.ReasonInvalidInput
		return domain.Document{}, fmt.Errorf(
			"failed to extract text from pdf, probably its scanned: %v: %w",
			err,
			core_errors.ErrInvalidArgument,
		)
	}

	document = domain.NewDocumentUninitialized(userID, documentUpload, extractedText)

	document, err = s.documentRepository.SaveDocument(ctx, document)
	if err != nil {
		reason = agent_metrics.ReasonFromError(err)
		return domain.Document{}, fmt.Errorf("upload document service: repository error: %w", err)
	}

	return document, nil
}
