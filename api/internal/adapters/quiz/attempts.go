package quiz

import (
	"context"
	"fmt"

	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/api/internal/core/ports"
)

func (c *QuizClient) StartAttempt(
	ctx context.Context,
	quizID int64,
) (int64, error) {
	response, err := c.client.StartAttempt(ctx, &agentv1.StartAttemptRequest{
		QuizId: quizID,
	})
	if err != nil {
		return 0, fmt.Errorf("start attempt: %w", err)
	}

	return response.GetAttemptId(), nil
}

func (c *QuizClient) SubmitAnswer(
	ctx context.Context,
	attemptID int64,
	questionID int64,
	selectedOptionIDs []int64,
	textAnswer string,
) error {
	if _, err := c.client.SubmitAnswer(ctx, &agentv1.SubmitAnswerRequest{
		AttemptId:         attemptID,
		QuestionId:        questionID,
		SelectedOptionIds: selectedOptionIDs,
		TextAnswer:        textAnswer,
	}); err != nil {
		return fmt.Errorf("submit answer: %w", err)
	}

	return nil
}

func (c *QuizClient) SubmitAttempt(
	ctx context.Context,
	attemptID int64,
) (ports.Attempt, []ports.GradedQuestion, error) {
	response, err := c.client.SubmitAttempt(ctx, &agentv1.SubmitAttemptRequest{
		AttemptId: attemptID,
	})
	if err != nil {
		return ports.Attempt{}, nil, fmt.Errorf("submit attempt: %w", err)
	}

	return fromProtoAttempt(response.GetAttempt()),
		fromProtoGradedQuestions(response.GetQuestions()),
		nil
}

func (c *QuizClient) GetAttempt(
	ctx context.Context,
	attemptID int64,
) (ports.Attempt, []ports.UserAnswer, []ports.GradedQuestion, error) {
	response, err := c.client.GetAttempt(ctx, &agentv1.GetAttemptRequest{
		AttemptId: attemptID,
	})
	if err != nil {
		return ports.Attempt{}, nil, nil, fmt.Errorf("get attempt: %w", err)
	}

	return fromProtoAttempt(response.GetAttempt()),
		fromProtoUserAnswers(response.GetAnswers()),
		fromProtoGradedQuestions(response.GetQuestions()),
		nil
}

func (c *QuizClient) ListUserAttempts(
	ctx context.Context,
	userID int64,
	limit int32,
	offset int32,
) ([]ports.Attempt, error) {
	response, err := c.client.ListUserAttempts(ctx, &agentv1.ListUserAttemptsRequest{
		UserId: userID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, fmt.Errorf("list user attempts: %w", err)
	}

	return fromProtoAttempts(response.GetAttempts()), nil
}
