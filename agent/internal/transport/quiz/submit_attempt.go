package quiz

import (
	"context"
	"fmt"
	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	"github.com/qury53/GC_learn/platform/auth"
	"google.golang.org/grpc/status"
)

func (t *QuizTransport) GetAttemptForGrading(ctx context.Context, req *agentv1.SubmitAttemptRequest) (*agentv1.SubmitAttemptResponse, error) {

	userId, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, fmt.Errorf("not authorized")
	}

	attempt, graded, err := t.service.SubmitAttempt(ctx, userId, req.GetAttemptId())
	if err != nil {
		return nil, status.Error(core_errors.RespondCode(err), err.Error())
	}

	return agentv1.SubmitAttemptResponse{Attempt: domain.toProtoAttempt(attempt)}

}
