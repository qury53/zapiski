package document

import (
	"context"
	"io"

	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/logger"
)

type DocumentService interface {
	Upload(
		ctx context.Context,
		meta ports.DocumentMeta,
		src io.Reader,
	) (ports.Document, error)

	Get(ctx context.Context, id int64) (ports.Document, error)
	Delete(ctx context.Context, id int64) error
}

type DocumentTransport struct {
	service DocumentService
	log     *logger.Logger
}

func NewDocumentTransport(
	service DocumentService,
	log *logger.Logger,
) *DocumentTransport {
	return &DocumentTransport{
		service: service,
		log:     log,
	}
}
