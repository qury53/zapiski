package document_transport

import (
	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func DocumentToProto(doc *domain.Document) *agentv1.Document {
	if doc == nil {
		return nil
	}

	res := &agentv1.Document{
		Id:        doc.ID,
		Filename:  doc.Filename,
		MimeType:  doc.MimeType,
		SizeBytes: doc.SizeBytes,
		Status:    documentStatusToProto(doc.Status),
		CreatedAt: timestamppb.New(doc.CreatedAt),
		UpdatedAt: timestamppb.New(doc.UpdatedAt),
	}

	if doc.Error != nil {
		errCopy := *doc.Error
		res.Error = &errCopy
	}

	return res
}

func DocumentsToProto(docs []*domain.Document) []*agentv1.Document {
	if len(docs) == 0 {
		return nil
	}

	res := make([]*agentv1.Document, 0, len(docs))
	for _, doc := range docs {
		res = append(res, DocumentToProto(doc))
	}

	return res
}

func documentStatusToProto(status domain.DocumentStatus) agentv1.DocumentStatus {
	switch status {
	case domain.DocumentStatusPending:
		return agentv1.DocumentStatus_DOCUMENT_STATUS_PENDING
	case domain.DocumentStatusReady:
		return agentv1.DocumentStatus_DOCUMENT_STATUS_READY
	case domain.DocumentStatusFailed:
		return agentv1.DocumentStatus_DOCUMENT_STATUS_FAILED
	default:
		return agentv1.DocumentStatus_DOCUMENT_STATUS_UNSPECIFIED
	}
}
