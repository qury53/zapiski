package document

import (
	"time"

	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/api/internal/core/ports"
)

func documentStatusFromProto(status agentv1.DocumentStatus) ports.DocumentStatus {
	switch status {
	case agentv1.DocumentStatus_DOCUMENT_STATUS_PENDING:
		return ports.DocumentStatusPending
	case agentv1.DocumentStatus_DOCUMENT_STATUS_READY:
		return ports.DocumentStatusReady
	case agentv1.DocumentStatus_DOCUMENT_STATUS_FAILED:
		return ports.DocumentStatusFailed
	default:
		return ports.DocumentStatusUnspecified
	}
}

func fromProtoDocument(document *agentv1.Document) ports.Document {
	if document == nil {
		return ports.Document{}
	}

	var createdAt time.Time
	if document.GetCreatedAt() != nil {
		createdAt = document.GetCreatedAt().AsTime()
	}

	var updatedAt time.Time
	if document.GetUpdatedAt() != nil {
		updatedAt = document.GetUpdatedAt().AsTime()
	}

	return ports.Document{
		ID:        document.GetId(),
		Filename:  document.GetFilename(),
		MimeType:  document.GetMimeType(),
		SizeBytes: document.GetSizeBytes(),
		Status:    documentStatusFromProto(document.GetStatus()),
		Error:     document.Error,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
}
