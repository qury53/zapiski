package notes

import (
	"context"
	"fmt"

	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/logger"
)

type NoteClient struct {
	client agentv1.NoteServiceClient
	log    *logger.Logger
}

func NewNoteClient(client agentv1.NoteServiceClient, log *logger.Logger) *NoteClient {
	return &NoteClient{client: client, log: log}
}

func (c *NoteClient) CreateNote(
	ctx context.Context,
	req ports.CreateNoteRequest,
) (ports.Note, error) {
	response, err := c.client.CreateNote(ctx, &agentv1.CreateNoteRequest{
		Title:   req.Title,
		Content: req.Content,
		ChatId:  req.ChatID,
	})
	if err != nil {
		return ports.Note{}, fmt.Errorf("create note: %w", err)
	}

	return fromProtoNote(response.GetNote()), nil
}

func (c *NoteClient) SaveNoteFromMessage(
	ctx context.Context,
	req ports.SaveNoteFromMessageRequest,
) (ports.Note, error) {
	response, err := c.client.SaveNoteFromMessage(ctx, &agentv1.SaveNoteFromMessageRequest{
		MessageId: req.MessageID,
		Title:     req.Title,
	})
	if err != nil {
		return ports.Note{}, fmt.Errorf("save note from message: %w", err)
	}

	return fromProtoNote(response.GetNote()), nil
}

func (c *NoteClient) GetNote(ctx context.Context, id int64) (ports.Note, error) {
	response, err := c.client.GetNote(ctx, &agentv1.GetNoteRequest{Id: id})
	if err != nil {
		return ports.Note{}, fmt.Errorf("get note: %w", err)
	}

	return fromProtoNote(response.GetNote()), nil
}

func (c *NoteClient) ListNotes(
	ctx context.Context,
	req ports.ListNotesRequest,
) ([]ports.Note, int64, error) {
	pbRequest := &agentv1.ListNotesRequest{
		Source: noteSourceToProto(req.Source),
		ChatId: req.ChatID,
	}
	if req.Limit != nil {
		limit := int64(*req.Limit)
		pbRequest.Limit = &limit
	}
	if req.Offset != nil {
		offset := int64(*req.Offset)
		pbRequest.Offset = &offset
	}

	response, err := c.client.ListNotes(ctx, pbRequest)
	if err != nil {
		return nil, 0, fmt.Errorf("list notes: %w", err)
	}

	notes := make([]ports.Note, 0, len(response.GetNotes()))
	for _, note := range response.GetNotes() {
		if note == nil {
			continue
		}
		notes = append(notes, fromProtoNote(note))
	}

	return notes, response.GetTotal(), nil
}

func (c *NoteClient) UpdateNote(
	ctx context.Context,
	id int64,
	req ports.UpdateNoteRequest,
) (ports.Note, error) {
	response, err := c.client.UpdateNote(ctx, &agentv1.UpdateNoteRequest{
		Id:      id,
		Version: req.Version,
		Title:   req.Title,
		Content: req.Content,
	})
	if err != nil {
		return ports.Note{}, fmt.Errorf("update note: %w", err)
	}

	return fromProtoNote(response.GetNote()), nil
}

func (c *NoteClient) DeleteNote(
	ctx context.Context,
	id int64,
	version *int64,
) error {
	if _, err := c.client.DeleteNote(ctx, &agentv1.DeleteNoteRequest{
		Id:      id,
		Version: version,
	}); err != nil {
		return fmt.Errorf("delete note: %w", err)
	}

	return nil
}
