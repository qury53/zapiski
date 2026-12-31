package agent_service

import (
	"context"
	"fmt"
	"strings"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

const (
	maxChatDocuments              = 5
	maxDocumentsContextChars      = 30000
	maxSingleDocumentContextChars = 20000
)

func (s *AgentService) GetChatDocuments(
	ctx context.Context,
	chatID int64,
	userID int64,
) ([]domain.Document, error) {
	if chatID <= 0 {
		return nil, fmt.Errorf(
			"get chat documents: chat id has to be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if userID <= 0 {
		return nil, fmt.Errorf(
			"get chat documents: userID has to be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	chat, err := s.chatRepository.GetChat(ctx, int(chatID))
	if err != nil {
		return nil, fmt.Errorf("get chat documents: get chat: %w", err)
	}

	if int64(chat.UserID) != userID {
		return nil, fmt.Errorf(
			"get chat documents: chat not found: %w",
			core_errors.ErrNotFound,
		)
	}

	documents, err := s.documentRepository.GetChatDocuments(ctx, chatID, userID)
	if err != nil {
		return nil, fmt.Errorf("get chat documents: %w", err)
	}

	return documents, nil
}

// validateRequestedDocuments проверяет, что документы принадлежат пользователю,
// готовы к использованию и содержат извлечённый текст. Возвращает уникальные id.
func (s *AgentService) validateRequestedDocuments(
	ctx context.Context,
	userID int64,
	documentIDs []int64,
) ([]int64, error) {
	if len(documentIDs) == 0 {
		return nil, nil
	}

	seen := make(map[int64]struct{}, len(documentIDs))
	unique := make([]int64, 0, len(documentIDs))

	for _, id := range documentIDs {
		if id <= 0 {
			return nil, fmt.Errorf(
				"invalid document id %d: %w",
				id,
				core_errors.ErrInvalidArgument,
			)
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}

		document, err := s.documentRepository.GetDocument(ctx, id, userID)
		if err != nil {
			return nil, fmt.Errorf("get document %d: %w", id, err)
		}

		if document.Status != domain.DocumentStatusReady {
			return nil, fmt.Errorf(
				"document %d is not ready: %w",
				id,
				core_errors.ErrInvalidArgument,
			)
		}

		if strings.TrimSpace(document.ExtractedText) == "" {
			return nil, fmt.Errorf(
				"document %d has no extracted text: %w",
				id,
				core_errors.ErrInvalidArgument,
			)
		}

		unique = append(unique, id)
	}

	if len(unique) > maxChatDocuments {
		return nil, fmt.Errorf(
			"too many documents, max %d: %w",
			maxChatDocuments,
			core_errors.ErrInvalidArgument,
		)
	}

	return unique, nil
}
