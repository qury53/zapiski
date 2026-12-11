package quiz

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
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
	model string,
	chatMode int,
) (domain.Quiz, error) {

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
			return domain.Quiz{}, fmt.Errorf("generate quiz: get note: %w", err)
		}

		content = note.Content
		noteID = &refID

		if note.ChatID != nil {
			v := int(*note.ChatID)
			chatID = &v
		}

	case domain.QuizSourceDocument:
		// TODO: подключить источник документов когда появится.
		return domain.Quiz{}, fmt.Errorf(
			"generate quiz: document source is not supported yet: %w",
			core_errors.ErrUnprocessableEntity,
		)

	default:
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

	chatRequest := domain.ChatRequest{
		ChatID:      chatID,
		MaxTokens:   &MaxTokens,
		Temperature: &Temperature,
		Model:       model,
		Messages: []domain.Message{
			{
				CreatedAt: time.Now(),
				Role:      domain.RoleSystem,
				Content:   domain.Prompt + content,
				ChatID:    messageChatID,
			},
		},
		ChatMode: domain.ChatMode(chatMode),
		UserID:   int(userID),
	}

	chatResponse, err := s.ai.GenerateCompletion(ctx, chatRequest)
	if err != nil {
		return domain.Quiz{}, fmt.Errorf("generate quiz: generate completion: %w", err)
	}

	quiz, err := parseJSONFromAItoQuiz(chatResponse)
	if err != nil {
		return domain.Quiz{}, fmt.Errorf("generate quiz: parse completion: %w", err)
	}

	quiz.UserId = userID
	quiz.Source = source
	quiz.NoteId = noteID
	quiz.DocumentId = documentID

	quizDB, err := s.repository.GenerateQuiz(ctx, quiz)
	if err != nil {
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
