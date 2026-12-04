package quiz_transport

import (
	"context"
	agentv1 "shared/pkg/proto/agent/v1"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	"github.com/qury53/GC_learn/platform/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *QuizTransport) CreateQuiz(
	ctx context.Context,
	req *agentv1.CreateQuizRequest,
) (*agentv1.CreateQuizResponse, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	document_id := req.GetDocumentId()
	note_id := req.GetNoteId()

	if document_id == 0 && note_id == 0 {
		return nil, status.Error(codes.InvalidArgument, "document or note not set")
	}

	quiz, err := t.quizService.CreateQuiz(ctx, userID, ToDomainCreateQuiz(req))
	if err != nil {
		return nil, status.Error(
			core_errors.RespondCode(err),
			"CreateQuiz error",
		)
	}

	return ToProtoCreateQuizResponse(quiz), nil
}
