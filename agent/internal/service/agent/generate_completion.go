package agent_service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	agent_metrics "github.com/qury53/GC_learn/agent/internal/core/metrics"
)

const (
	// лимит контекстного окна, чем больше, тем пизже ответы в долгосроке, но дороже по токенам
	chatContextLimit = 20
)

func (s *AgentService) GenerateCompletion(
	ctx context.Context,
	request domain.ChatRequest,
) (resp domain.ChatResponse, err error) {
	reason := agent_metrics.ReasonInternalError
	defer func() {
		if s.metrics == nil {
			return
		}

		if err == nil {
			s.metrics.ChatCompletionSuccess()
			s.metrics.ObserveTokenUsage(
				string(resp.Model),
				resp.Usage.InputTokens,
				resp.Usage.OutputTokens,
				resp.Usage.TotalTokens,
				resp.Usage.CachedTokens,
			)
			return
		}

		s.metrics.ChatCompletionFailure(reason)
	}()

	request, newMessages, err := s.prepareChatRequest(ctx, request)
	if err != nil {
		reason = agent_metrics.ReasonFromError(err)
		return domain.ChatResponse{}, err
	}

	resp, err = s.aiProvider.GenerateCompletion(ctx, request)
	if err != nil {
		reason = agent_metrics.AIReasonFromError(err)
		return domain.ChatResponse{}, err
	}

	s.saveChatMessages(ctx, *request.ChatID, newMessages, resp.Content)

	return resp, nil
}

func (s *AgentService) GenerateCompletionStream(
	ctx context.Context,
	request domain.ChatRequest,
	onChunk func(domain.ChatStreamChunk) error,
) (resp domain.ChatResponse, err error) {
	reason := agent_metrics.ReasonInternalError
	defer func() {
		if s.metrics == nil {
			return
		}

		if err == nil {
			s.metrics.ChatCompletionSuccess()
			s.metrics.ObserveTokenUsage(
				string(resp.Model),
				resp.Usage.InputTokens,
				resp.Usage.OutputTokens,
				resp.Usage.TotalTokens,
				resp.Usage.CachedTokens,
			)
			return
		}

		s.metrics.ChatCompletionFailure(reason)
	}()

	request, newMessages, err := s.prepareChatRequest(ctx, request)
	if err != nil {
		reason = agent_metrics.ReasonFromError(err)
		return domain.ChatResponse{}, err
	}

	resp, err = s.aiProvider.StreamCompletion(
		ctx,
		request,
		func(delta string) error {
			if onChunk == nil {
				return nil
			}
			return onChunk(domain.ChatStreamChunk{Content: delta})
		},
	)
	if err != nil {
		reason = agent_metrics.AIReasonFromError(err)
		return domain.ChatResponse{}, err
	}

	s.saveChatMessages(ctx, *request.ChatID, newMessages, resp.Content)

	return resp, nil
}

// prepareChatRequest валидирует запрос, находит или создаёт чат, подмешивает
// историю и системный промпт. Возвращает готовый запрос и новые сообщения
// пользователя (без истории), чтобы потом сохранить их в БД.
func (s *AgentService) prepareChatRequest(
	ctx context.Context,
	request domain.ChatRequest,
) (domain.ChatRequest, []domain.Message, error) {
	if request.UserID <= 0 {
		return domain.ChatRequest{}, nil, fmt.Errorf(
			"GenerateCompletion service: userID has to be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	// Роли system/assistant от клиента подменяют системный промпт и историю.
	for _, m := range request.Messages {
		if m.Role != domain.RoleUser {
			return domain.ChatRequest{}, nil, fmt.Errorf(
				"GenerateCompletion service: only user messages are allowed: %w",
				core_errors.ErrInvalidArgument,
			)
		}
	}

	requestedDocumentIDs, err := s.validateRequestedDocuments(
		ctx,
		int64(request.UserID),
		request.DocumentIDs,
	)
	if err != nil {
		return domain.ChatRequest{}, nil, fmt.Errorf(
			"GenerateCompletion service: %w",
			err,
		)
	}

	var (
		chat domain.Chat
	)

	if request.ChatID == nil {
		chat, err = s.chatRepository.CreateChat(ctx, domain.NewChatUninitialized(
			request.UserID,
			request.ChatMode,
		))

		if err != nil {
			s.log.Info(
				"failed to create chat",
				slog.Int("userID", request.UserID),
				slog.Any("error", err),
			)

			return domain.ChatRequest{}, nil, fmt.Errorf(
				"GenerateCompletion service: failed to create chat: %w",
				err,
			)
		}

		request.ChatID = &chat.ID
	} else {
		chat, err = s.chatRepository.GetChat(ctx, *request.ChatID)
		if err != nil {
			s.log.Info(
				"failed to get chat",
				slog.Int("chatID", *request.ChatID),
				slog.Any("error", err),
			)

			return domain.ChatRequest{}, nil, fmt.Errorf(
				"GenerateCompletion service: failed to get chat: %w",
				err,
			)
		}

		// Чужой чат неотличим от отсутствующего.
		if chat.UserID != request.UserID {
			return domain.ChatRequest{}, nil, fmt.Errorf(
				"GenerateCompletion service: chat not found: %w",
				core_errors.ErrNotFound,
			)
		}

		// Режим берём из БД, а не из запроса клиента.
		request.ChatMode = chat.Mode
	}

	documents, err := s.attachAndLoadChatDocuments(
		ctx,
		int64(*request.ChatID),
		int64(request.UserID),
		requestedDocumentIDs,
	)
	if err != nil {
		return domain.ChatRequest{}, nil, fmt.Errorf(
			"GenerateCompletion service: %w",
			err,
		)
	}

	msgContext, err := s.messageRepository.GetMessages(
		ctx,
		*request.ChatID,
		chatContextLimit,
		0,
	)
	if err != nil {
		s.log.Debug(
			"failed to get chat context",
			slog.Int("chatID", *request.ChatID),
			slog.Any("error", err),
		)

		return domain.ChatRequest{}, nil, fmt.Errorf("generate completion: %w", err)
	}

	// Новые сообщения запоминаем до склейки с историей: в склейке к ним
	// добавляется system-промпт, и индекс «сколько было контекста» уже не работает.
	newMessages := request.Messages

	messages := make([]domain.Message, 0, len(msgContext)+len(newMessages)+1)

	switch request.ChatMode {
	case domain.ModeSupport:
		messages = append(messages, domain.Message{
			Role:    domain.RoleSystem,
			Content: supportSystemPrompt,
		})
	case domain.ModeFull:
		messages = append(messages, domain.Message{
			Role:    domain.RoleSystem,
			Content: fullSystemPrompt,
		})
	}

	if len(documents) > 0 {
		messages = append(messages, domain.Message{
			Role:    domain.RoleSystem,
			Content: buildChatDocumentsPrompt(documents),
		})
	}

	messages = append(messages, msgContext...)
	messages = append(messages, newMessages...)

	request.Messages = messages

	return request, newMessages, nil
}

func (s *AgentService) attachAndLoadChatDocuments(
	ctx context.Context,
	chatID int64,
	userID int64,
	documentIDs []int64,
) ([]domain.Document, error) {
	if len(documentIDs) > 0 {
		existing, err := s.documentRepository.GetChatDocuments(ctx, chatID, userID)
		if err != nil {
			return nil, fmt.Errorf("get chat documents: %w", err)
		}

		attached := make(map[int64]struct{}, len(existing))
		for _, document := range existing {
			attached[document.ID] = struct{}{}
		}

		newCount := 0
		for _, id := range documentIDs {
			if _, ok := attached[id]; !ok {
				newCount++
			}
		}

		if len(existing)+newCount > maxChatDocuments {
			return nil, fmt.Errorf(
				"too many documents in chat, max %d: %w",
				maxChatDocuments,
				core_errors.ErrInvalidArgument,
			)
		}

		if err := s.documentRepository.AttachChatDocuments(
			ctx,
			chatID,
			userID,
			documentIDs,
		); err != nil {
			return nil, fmt.Errorf("attach chat documents: %w", err)
		}
	}

	documents, err := s.documentRepository.GetChatDocuments(ctx, chatID, userID)
	if err != nil {
		return nil, fmt.Errorf("get chat documents: %w", err)
	}

	return documents, nil
}

func (s *AgentService) saveChatMessages(
	ctx context.Context,
	chatID int,
	newMessages []domain.Message,
	assistantContent string,
) {
	for _, m := range newMessages {
		if m.Role == domain.RoleUser {
			if _, err := s.messageRepository.Create(ctx, domain.Message{
				ChatID:  chatID,
				Role:    m.Role,
				Content: m.Content,
			}); err != nil {
				s.log.Error("failed to save user message", slog.Any("error", err))
			}
		}
	}

	if _, err := s.messageRepository.Create(ctx, domain.Message{
		ChatID:  chatID,
		Role:    domain.RoleAssistant,
		Content: assistantContent,
	}); err != nil {
		s.log.Error("failed to save assistant message", slog.Any("error", err))
	}
}
