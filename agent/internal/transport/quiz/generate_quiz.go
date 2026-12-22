package quiz

import (
	"context"
	"log/slog"

	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	"github.com/qury53/GC_learn/platform/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *QuizTransport) GenerateQuiz(
	ctx context.Context,
	req *agentv1.GenerateQuizRequest,
) (*agentv1.GenerateQuizResponse, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	var (
		source domain.QuizSource
		refID  int64
	)

	switch src := req.GetSource().(type) {
	case *agentv1.GenerateQuizRequest_NoteId:
		source, refID = domain.QuizSourceNote, src.NoteId
	case *agentv1.GenerateQuizRequest_DocumentId:
		source, refID = domain.QuizSourceDocument, src.DocumentId
	default:
		return nil, status.Error(
			codes.InvalidArgument,
			"exactly one of note_id or document_id must be provided",
		)
	}

	if refID <= 0 {
		return nil, status.Error(codes.InvalidArgument, "source id must be positive")
	}

	quiz, err := t.service.GenerateQuiz(
		ctx,
		userID,
		source,
		refID,
		req.GetQuestionCount(),
		domain.ChatModel(req.GetModel()),
		int(req.GetChatMode()),
	)
	if err != nil {
		t.log.Warn("generate quiz error", slog.Any("error", err))

		return nil, status.Error(core_errors.RespondCode(err), err.Error())
	}

	return &agentv1.GenerateQuizResponse{Quiz: toProtoQuiz(quiz)}, nil
}
