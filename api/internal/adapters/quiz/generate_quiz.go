package quiz

import (
	"context"
	"fmt"

	agentv1 "shared/pkg/proto/agent/v1"

	core_errors "github.com/qury53/GC_learn/api/internal/core/errors"
	"github.com/qury53/GC_learn/api/internal/core/ports"
)

func (c *QuizClient) GenerateQuiz(
	ctx context.Context,
	req ports.GenerateQuizRequest,
) (ports.Quiz, error) {
	pbRequest := &agentv1.GenerateQuizRequest{
		QuestionCount: req.QuestionCount,
		Model:         req.Model,
		ChatMode:      req.ChatMode,
	}

	switch {
	case req.NoteID != nil && req.DocumentID != nil:
		return ports.Quiz{}, fmt.Errorf(
			"generate quiz: both note_id and document_id provided: %w",
			core_errors.ErrInvalidArgument,
		)
	case req.NoteID != nil:
		pbRequest.Source = &agentv1.GenerateQuizRequest_NoteId{NoteId: *req.NoteID}
	case req.DocumentID != nil:
		pbRequest.Source = &agentv1.GenerateQuizRequest_DocumentId{DocumentId: *req.DocumentID}
	default:
		return ports.Quiz{}, fmt.Errorf(
			"generate quiz: note_id or document_id is required: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	response, err := c.client.GenerateQuiz(ctx, pbRequest)
	if err != nil {
		return ports.Quiz{}, fmt.Errorf("generate quiz: %w", err)
	}

	return fromProtoQuiz(response.GetQuiz()), nil
}
