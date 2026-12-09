package document

import (
	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/platform/logger"
)

type DocumentClient struct {
	client agentv1.DocumentServiceClient
	log    *logger.Logger
}

func NewDocumentClient(
	client agentv1.DocumentServiceClient,
	log *logger.Logger,
) *DocumentClient {
	return &DocumentClient{
		client: client,
		log:    log,
	}
}
