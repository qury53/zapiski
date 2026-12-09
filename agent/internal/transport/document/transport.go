package document_transport

import (
	"context"
	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

type DocumentTransport struct {
	agentv1.UnimplementedDocumentServiceServer
	documentService DocumentService
}

type DocumentService interface {
	UploadDocument(
		ctx context.Context,
		userID int64,
		document domain.UploadDocument,
	) (domain.Document, error)

	GetDocument(
		ctx context.Context,
		id int64,
		userID int64,
	) (domain.Document, error)

	DeleteDocument(
		ctx context.Context,
		id int64,
		userID int64,
	) error
}

func NewDocumentTransport(documentService DocumentService) *DocumentTransport {
	return &DocumentTransport{
		documentService: documentService,
	}
}
