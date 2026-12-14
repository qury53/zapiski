package document

import (
	"context"
	"fmt"
	"io"

	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/logger"
)

type DocumentClient interface {
	UploadDocument(
		ctx context.Context,
		meta ports.DocumentMeta,
		src io.Reader,
	) (ports.Document, error)

	GetDocument(ctx context.Context, id int64) (ports.Document, error)
	DeleteDocument(ctx context.Context, id int64) error
}

type DocumentService struct {
	client DocumentClient
	log    *logger.Logger
}

func NewDocumentService(
	client DocumentClient,
	log *logger.Logger,
) *DocumentService {
	return &DocumentService{
		client: client,
		log:    log,
	}
}

func (s *DocumentService) Upload(
	ctx context.Context,
	meta ports.DocumentMeta,
	src io.Reader,
) (ports.Document, error) {
	document, err := s.client.UploadDocument(ctx, meta, src)
	if err != nil {
		return ports.Document{}, fmt.Errorf("upload document: %w", err)
	}

	return document, nil
}

func (s *DocumentService) Get(
	ctx context.Context,
	id int64,
) (ports.Document, error) {
	document, err := s.client.GetDocument(ctx, id)
	if err != nil {
		return ports.Document{}, fmt.Errorf("get document: %w", err)
	}

	return document, nil
}

func (s *DocumentService) Delete(
	ctx context.Context,
	id int64,
) error {
	if err := s.client.DeleteDocument(ctx, id); err != nil {
		return fmt.Errorf("delete document: %w", err)
	}

	return nil
}
