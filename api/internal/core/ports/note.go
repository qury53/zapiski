package ports

import (
	"context"
	"time"
)

type NoteSource string

const (
	NoteSourceUnspecified NoteSource = "unspecified"
	NoteSourceManual      NoteSource = "manual"
	NoteSourceMessage     NoteSource = "message"
)

type Note struct {
	ID              int64      `json:"id"`
	Title           string     `json:"title"`
	Content         string     `json:"content"`
	Source          NoteSource `json:"source"`
	ChatID          *int64     `json:"chat_id,omitempty"`
	SourceMessageID *int64     `json:"source_message_id,omitempty"`
	Version         int64      `json:"version"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type CreateNoteRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	ChatID  *int64 `json:"chat_id,omitempty"`
}

type UpdateNoteRequest struct {
	Version int64  `json:"version"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

type SaveNoteFromMessageRequest struct {
	MessageID int64   `json:"message_id"`
	Title     *string `json:"title,omitempty"`
}

type ListNotesRequest struct {
	Limit  *int32     `json:"-"`
	Offset *int32     `json:"-"`
	Source NoteSource `json:"-"`
	ChatID *int64     `json:"-"`
}

type ListNotesResponse struct {
	Notes []Note `json:"notes"`
	Total int64  `json:"total"`
}

type NoteClient interface {
	CreateNote(ctx context.Context, req CreateNoteRequest) (Note, error)
	SaveNoteFromMessage(ctx context.Context, req SaveNoteFromMessageRequest) (Note, error)
	GetNote(ctx context.Context, id int64) (Note, error)
	ListNotes(ctx context.Context, req ListNotesRequest) ([]Note, int64, error)
	UpdateNote(ctx context.Context, id int64, req UpdateNoteRequest) (Note, error)
	DeleteNote(ctx context.Context, id int64, version *int64) error
}
