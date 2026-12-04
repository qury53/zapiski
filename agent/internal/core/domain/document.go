package domain

import "time"

type DocumentStatus int32

const (
	DocumentStatusUnspecified DocumentStatus = 0
	DocumentStatusPending     DocumentStatus = 1
	DocumentStatusReady       DocumentStatus = 2
	DocumentStatusFailed      DocumentStatus = 3
)

type Document struct {
	ID            int64          `json:"id" db:"id"`
	Filename      string         `json:"filename" db:"filename"`
	MimeType      string         `json:"mime_type" db:"mime_type"`
	SizeBytes     int64          `json:"size_bytes" db:"size_bytes"`
	ExtractedText string         `json:"-" db:"extracted_text"`
	Status        DocumentStatus `json:"status" db:"status"`
	Error         *string        `json:"error,omitempty" db:"error"`
	CreatedAt     time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at" db:"updated_at"`
}
