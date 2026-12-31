package quiz

import (
	"context"
	"fmt"
	"strings"

	core_errors "github.com/qury53/GC_learn/api/internal/core/errors"
	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/logger"
	"github.com/qury53/GC_learn/platform/tracing"
)

const (
	defaultAttemptsLimit = 50
	maxAttemptsLimit     = 100
)

type QuizService struct {
	client ports.QuizClient
	log    *logger.Logger
}

func NewQuizService(
	client ports.QuizClient,
	log *logger.Logger,
) *QuizService {
	return &QuizService{
		client: client,
		log:    log,
	}
}

func (s *QuizService) GenerateQuiz(
	ctx context.Context,
	req ports.GenerateQuizRequest,
) (ports.Quiz, error) {
	ctx, span := tracing.StartSpan(ctx, "quiz.generate_quiz")
	defer span.End()

	req.Model = strings.TrimSpace(req.Model)

	if err := validateGenerateQuizRequest(req); err != nil {
		return ports.Quiz{}, fmt.Errorf("generate quiz: %w", err)
	}

	quiz, err := s.client.GenerateQuiz(ctx, req)
	if err != nil {
		return ports.Quiz{}, fmt.Errorf("generate quiz: %w", err)
	}

	return quiz, nil
}

func (s *QuizService) GetQuiz(
	ctx context.Context,
	quizID int64,
) (ports.Quiz, error) {
	ctx, span := tracing.StartSpan(ctx, "quiz.get_quiz")
	defer span.End()

	if quizID <= 0 {
		return ports.Quiz{}, fmt.Errorf("quiz id must be positive: %w", core_errors.ErrInvalidArgument)
	}

	quiz, err := s.client.GetQuiz(ctx, quizID)
	if err != nil {
		return ports.Quiz{}, fmt.Errorf("get quiz: %w", err)
	}

	return quiz, nil
}

func (s *QuizService) StartAttempt(
	ctx context.Context,
	quizID int64,
) (int64, error) {
	ctx, span := tracing.StartSpan(ctx, "quiz.start_attempt")
	defer span.End()

	if quizID <= 0 {
		return 0, fmt.Errorf("quiz id must be positive: %w", core_errors.ErrInvalidArgument)
	}

	attemptID, err := s.client.StartAttempt(ctx, quizID)
	if err != nil {
		return 0, fmt.Errorf("start attempt: %w", err)
	}

	return attemptID, nil
}

func (s *QuizService) SubmitAnswer(
	ctx context.Context,
	attemptID int64,
	questionID int64,
	selectedOptionIDs []int64,
	textAnswer string,
) error {
	ctx, span := tracing.StartSpan(ctx, "quiz.submit_answer")
	defer span.End()

	if attemptID <= 0 {
		return fmt.Errorf("attempt id must be positive: %w", core_errors.ErrInvalidArgument)
	}

	if questionID <= 0 {
		return fmt.Errorf("question id must be positive: %w", core_errors.ErrInvalidArgument)
	}

	if err := s.client.SubmitAnswer(ctx, attemptID, questionID, selectedOptionIDs, textAnswer); err != nil {
		return fmt.Errorf("submit answer: %w", err)
	}

	return nil
}

func (s *QuizService) SubmitAttempt(
	ctx context.Context,
	attemptID int64,
) (ports.Attempt, []ports.GradedQuestion, error) {
	ctx, span := tracing.StartSpan(ctx, "quiz.submit_attempt")
	defer span.End()

	if attemptID <= 0 {
		return ports.Attempt{}, nil,
			fmt.Errorf("attempt id must be positive: %w", core_errors.ErrInvalidArgument)
	}

	attempt, questions, err := s.client.SubmitAttempt(ctx, attemptID)
	if err != nil {
		return ports.Attempt{}, nil, fmt.Errorf("submit attempt: %w", err)
	}

	return attempt, questions, nil
}

func (s *QuizService) GetAttempt(
	ctx context.Context,
	attemptID int64,
) (ports.Attempt, []ports.UserAnswer, []ports.GradedQuestion, error) {
	if attemptID <= 0 {
		return ports.Attempt{}, nil, nil,
			fmt.Errorf("attempt id must be positive: %w", core_errors.ErrInvalidArgument)
	}

	attempt, answers, questions, err := s.client.GetAttempt(ctx, attemptID)
	if err != nil {
		return ports.Attempt{}, nil, nil, fmt.Errorf("get attempt: %w", err)
	}

	return attempt, answers, questions, nil
}

func (s *QuizService) ListUserAttempts(
	ctx context.Context,
	userID int64,
	limit int32,
	offset int32,
) ([]ports.Attempt, error) {
	ctx, span := tracing.StartSpan(ctx, "quiz.list_user_attempts")
	defer span.End()

	if userID <= 0 {
		return nil, fmt.Errorf("user is not authenticated: %w", core_errors.ErrUnauthorized)
	}

	if limit <= 0 {
		limit = defaultAttemptsLimit
	}
	if limit > maxAttemptsLimit {
		limit = maxAttemptsLimit
	}
	if offset < 0 {
		return nil, fmt.Errorf("offset must be non-negative: %w", core_errors.ErrInvalidArgument)
	}

	attempts, err := s.client.ListUserAttempts(ctx, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list user attempts: %w", err)
	}

	return attempts, nil
}

func validateGenerateQuizRequest(req ports.GenerateQuizRequest) error {
	if len([]rune(req.Model)) > 100 {
		return fmt.Errorf("invalid model: %w", core_errors.ErrInvalidArgument)
	}

	if req.NoteID == nil && req.DocumentID == nil {
		return fmt.Errorf("note_id or document_id is required: %w", core_errors.ErrInvalidArgument)
	}

	if req.NoteID != nil && req.DocumentID != nil {
		return fmt.Errorf("only one of note_id or document_id is allowed: %w", core_errors.ErrInvalidArgument)
	}

	if req.NoteID != nil && *req.NoteID <= 0 {
		return fmt.Errorf("note_id must be positive: %w", core_errors.ErrInvalidArgument)
	}

	if req.DocumentID != nil && *req.DocumentID <= 0 {
		return fmt.Errorf("document_id must be positive: %w", core_errors.ErrInvalidArgument)
	}

	return nil
}
