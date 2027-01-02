package quiz

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	agent_metrics "github.com/qury53/GC_learn/agent/internal/core/metrics"
)

var (
	MaxTokens   = 5000
	Temperature = 0.3
)

func (s *QuizService) GenerateQuiz(
	ctx context.Context,
	userID int64,
	source domain.QuizSource,
	refID int64,
	questionCount int32,
	model domain.ChatModel,
	chatMode int,
) (quizDB domain.Quiz, err error) {
	sourceLabel := quizSourceLabel(source)
	reason := agent_metrics.ReasonInternalError
	defer func() {
		if s.metrics == nil {
			return
		}

		if err == nil {
			s.metrics.QuizGenerationSuccess(sourceLabel)
			return
		}

		s.metrics.QuizGenerationFailure(reason, sourceLabel)
	}()

	var (
		content    string
		noteID     *int64
		documentID *int64
		chatID     *int
	)

	switch source {
	case domain.QuizSourceNote:
		note, err := s.note.GetNote(ctx, refID, userID)
		if err != nil {
			reason = agent_metrics.ReasonFromError(err)
			return domain.Quiz{}, fmt.Errorf("generate quiz: get note: %w", err)
		}

		content = note.Content
		noteID = &refID

		if note.ChatID != nil {
			v := int(*note.ChatID)
			chatID = &v
		}

	case domain.QuizSourceDocument:
		document, err := s.document.GetDocument(ctx, refID, userID)
		if err != nil {
			reason = agent_metrics.ReasonFromError(err)
			return domain.Quiz{}, fmt.Errorf("generate quiz: get document: %w", err)
		}

		if document.Status != domain.DocumentStatusReady {
			reason = agent_metrics.ReasonUnprocessable
			return domain.Quiz{}, fmt.Errorf(
				"generate quiz: document is not ready: %w",
				core_errors.ErrUnprocessableEntity,
			)
		}

		content = strings.TrimSpace(document.ExtractedText)
		if content == "" {
			reason = agent_metrics.ReasonUnprocessable
			return domain.Quiz{}, fmt.Errorf(
				"generate quiz: document has no extracted text: %w",
				core_errors.ErrUnprocessableEntity,
			)
		}

		documentID = &refID

	default:
		reason = agent_metrics.ReasonInvalidInput
		return domain.Quiz{}, fmt.Errorf(
			"generate quiz: unknown source %d: %w",
			source,
			core_errors.ErrInvalidArgument,
		)
	}

	var messageChatID int
	if chatID != nil {
		messageChatID = *chatID
	}

	prompt := domain.Prompt
	if questionCount > 0 {
		prompt += fmt.Sprintf("\nСгенерируй ровно %d вопросов.\n", questionCount)
	}
	prompt += "\nКонспект:\n" + content

	chatRequest := domain.ChatRequest{
		ChatID:      chatID,
		MaxTokens:   &MaxTokens,
		Temperature: &Temperature,
		Model:       model,
		Messages: []domain.Message{
			{
				CreatedAt: time.Now(),
				Role:      domain.RoleSystem,
				Content:   prompt,
				ChatID:    messageChatID,
			},
		},
		ChatMode: domain.ChatMode(chatMode),
		UserID:   int(userID),
	}

	chatResponse, err := s.ai.GenerateCompletion(ctx, chatRequest)
	if err != nil {
		reason = agent_metrics.AIReasonFromError(err)
		return domain.Quiz{}, fmt.Errorf("generate quiz: generate completion: %w", err)
	}

	quiz, err := parseJSONFromAItoQuiz(chatResponse)
	if err != nil {
		reason = agent_metrics.ReasonParseError
		return domain.Quiz{}, fmt.Errorf("generate quiz: parse completion: %w", err)
	}

	quiz.UserId = userID
	quiz.Source = source
	quiz.NoteId = noteID
	quiz.DocumentId = documentID

	quizDB, err = s.repository.GenerateQuiz(ctx, quiz)
	if err != nil {
		reason = agent_metrics.ReasonFromError(err)
		return domain.Quiz{}, fmt.Errorf("generate quiz: save: %w", err)
	}

	return quizDB, nil
}

func parseJSONFromAItoQuiz(chatResponse domain.ChatResponse) (domain.Quiz, error) {
	var quiz domain.Quiz

	if err := json.Unmarshal([]byte(chatResponse.Content), &quiz); err != nil {
		return domain.Quiz{}, fmt.Errorf("failed to parse quiz: %w", err)
	}

	quiz.Status = domain.QuizStatusReady
	quiz.QuestionCount = int32(len(quiz.Questions))

	for i := range quiz.Questions {
		quiz.Questions[i].Position = int32(i + 1)

		for j := range quiz.Questions[i].Options {
			quiz.Questions[i].Options[j].Position = int32(j + 1)
		}
	}

	return quiz, nil
}

func quizSourceLabel(source domain.QuizSource) string {
	switch source {
	case domain.QuizSourceNote:
		return agent_metrics.QuizSourceNote
	case domain.QuizSourceDocument:
		return agent_metrics.QuizSourceDocument
	case domain.QuizSourceManual:
		return agent_metrics.QuizSourceManual
	default:
		return agent_metrics.QuizSourceUnspecified
	}
}
