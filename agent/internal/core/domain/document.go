package domain

import (
	"os"
	"time"
)

type DocumentStatus int32

const (
	DocumentStatusUnspecified DocumentStatus = 0
	DocumentStatusPending     DocumentStatus = 1
	DocumentStatusReady       DocumentStatus = 2
	DocumentStatusFailed      DocumentStatus = 3
)

type Document struct {
	ID            int64
	UserID        int64
	Filename      string
	MimeType      string
	SizeBytes     int64
	ExtractedText string
	Status        DocumentStatus
	Error         *string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     *time.Time
}

func NewDocumentUninitialized(
	userID int64,
	upload UploadDocument,
	extractedText string,
) Document {
	now := time.Now()

	return Document{
		ID:            DocIDUninitialized,
		UserID:        userID,
		Filename:      upload.Filename,
		MimeType:      upload.MimeType,
		SizeBytes:     upload.SizeBytes,
		ExtractedText: extractedText,
		Status:        DocumentStatusReady,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

type UploadDocument struct {
	Filename  string
	MimeType  string
	SizeBytes int64
	Reader    *os.File
}
