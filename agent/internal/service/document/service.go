package document_service

import (
	"context"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	agent_metrics "github.com/qury53/GC_learn/agent/internal/core/metrics"
)

type DocumentService struct {
	documentRepository DocumentRepository
	metrics            *agent_metrics.Metrics
}

type DocumentRepository interface {
	SaveDocument(ctx context.Context, document domain.Document) (domain.Document, error)
	GetDocument(ctx context.Context, id int64, userID int64) (domain.Document, error)
	DeleteDocument(ctx context.Context, id int64, userID int64) error
}

func NewDocumentService(
	documentRepository DocumentRepository,
	metrics *agent_metrics.Metrics,
) *DocumentService {
	return &DocumentService{
		documentRepository: documentRepository,
		metrics:            metrics,
	}
}
