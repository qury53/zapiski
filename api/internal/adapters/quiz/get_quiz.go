package quiz

import (
	"context"
	"fmt"

	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/api/internal/core/ports"
)

func (c *QuizClient) GetQuiz(
	ctx context.Context,
	quizID int64,
) (ports.Quiz, error) {
	quiz, err := c.client.GetQuiz(ctx, &agentv1.GetQuizRequest{QuizId: quizID})
	if err != nil {
		return ports.Quiz{}, fmt.Errorf("get quiz: %w", err)
	}

	return fromProtoQuiz(quiz), nil
}
