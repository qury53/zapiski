package quiz_transport

import (
	"context"
	agentv1 "shared/pkg/proto/agent/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *QuizTransport) CreateQuiz(
	ctx context.Context,
	req *agentv1.CreateQuizRequest,
) (*agentv1.CreateQuizResponse, error) {
	document_id := req.GetDocumentId()
	note_id := req.GetNoteId()

	if document_id == 0 && note_id == 0 {
		return nil, status.Error(codes.InvalidArgument, "document or note not set")
	}

	t.quizService.CreateQuiz()
}
