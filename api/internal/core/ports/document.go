package ports

import "time"

type DocumentStatus string

const (
	DocumentStatusUnspecified DocumentStatus = "DOCUMENT_STATUS_UNSPECIFIED"
	DocumentStatusPending     DocumentStatus = "DOCUMENT_STATUS_PENDING"
	DocumentStatusReady       DocumentStatus = "DOCUMENT_STATUS_READY"
	DocumentStatusFailed      DocumentStatus = "DOCUMENT_STATUS_FAILED"
)

type DocumentMeta struct {
	Filename  string `json:"filename"`
	MimeType  string `json:"mime_type"`
	SizeBytes int64  `json:"size_bytes"`
}

type Document struct {
	ID        int64          `json:"id"`
	Filename  string         `json:"filename"`
	MimeType  string         `json:"mime_type"`
	SizeBytes int64          `json:"size_bytes"`
	Status    DocumentStatus `json:"status"`
	Error     *string        `json:"error,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}
