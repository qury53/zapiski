package ports

import "time"

type DocumentStatus string

const (
	DocumentStatusUnspecified DocumentStatus = "unspecified"
	DocumentStatusPending     DocumentStatus = "pending"
	DocumentStatusReady       DocumentStatus = "ready"
	DocumentStatusFailed      DocumentStatus = "failed"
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
