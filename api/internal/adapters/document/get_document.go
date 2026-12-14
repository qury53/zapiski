package document

import (
	"context"
	"fmt"

	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/api/internal/core/ports"
)

func (c *DocumentClient) GetDocument(
	ctx context.Context,
	id int64,
) (ports.Document, error) {
	response, err := c.client.GetDocument(ctx, &agentv1.GetDocumentRequest{
		DocumentId: id,
	})
	if err != nil {
		return ports.Document{}, fmt.Errorf("get document: %w", err)
	}

	return fromProtoDocument(response.GetDocument()), nil
}

func (c *DocumentClient) DeleteDocument(
	ctx context.Context,
	id int64,
) error {
	if _, err := c.client.DeleteDocument(ctx, &agentv1.DeleteDocumentRequest{
		DocumentId: id,
	}); err != nil {
		return fmt.Errorf("delete document: %w", err)
	}

	return nil
}
