package quiz_service

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (s *QuizService) generateQuestions(
	ctx context.Context,
	userID int64,
	quiz_summary domain.QuizSummary,
) {
	var content string
	if quiz_summary.Source == domain.QuizSourceNote {
		if quiz_summary.NoteID == nil {
			s.log.Warn(
				"generateQuestions service: note is source but noteID is nil",
				slog.Any("error", core_errors.ErrInvalidArgument),
			)
			return
		}

		note, err := s.noteGetter.GetNote(ctx, *quiz_summary.NoteID, userID)
		if err != nil {
			s.log.Warn(
				"generateQuestions service: failed to get note",
				slog.Any("error", err),
			)
		}

		content = note.Content
	} else if quiz_summary.Source == domain.QuizSourceDocument {
		if quiz_summary.DocumentID == nil {
			s.log.Warn(
				"generateQuestions service: document is source but documentID is nil",
				slog.Any("error", core_errors.ErrInvalidArgument),
			)
			return
		}

		document, err := s.documentGetter.GetDocument(ctx, *quiz_summary.DocumentID)
		if err != nil {
			s.log.Warn(
				"generateQuestions service: failed to get document",
				slog.Any("error", err),
			)
		}

		content = document.ExtractedText
	}

	resp, err := s.aiProvider.GenerateCompletion(ctx, domain.ChatRequest{
		Model: "deepseek-v4-pro", //потом вынесу хуле
		Messages: []domain.Message{
			domain.Message{
				CreatedAt: time.Now(),
				Role:      domain.RoleSystem,
				Content:   generateQuizPrompt,
				ID:        -1,
				ChatID:    -1,
			},
			domain.Message{
				CreatedAt: time.Now(),
				Role:      domain.RoleUser,
				Content:   content,
				ID:        -1,
				ChatID:    -1,
			},
		},
	})

	if err != nil {
		s.log.Info(
			"generate questions: failed to generate",
			slog.Any("error", err),
		)
	}

	var questions domain.QuestionsGenResponse
	if err := json.Unmarshal([]byte(resp.Content), &questions); err != nil {
		s.log.Info(
			"generate questions",
			slog.Any("error", err),
		)
	}

	//s.quizRepository.CreateQuestions(ctx)
}
