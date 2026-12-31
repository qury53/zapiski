package handler

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/qury53/GC_learn/bot/internal/core/domain"
)

const (
	newsCallbackToday = "news:today"
	newsCallbackWeek  = "news:week"
	newsCallbackMonth = "news:month"
	newsCallbackAll   = "news:all"

	// Ограничение Telegram на длину одного сообщения.
	maxTelegramMessageLength = 4096
)

// NewsCallback показывает меню выбора периода новостей.
func (h *Handler) NewsCallback(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}

	_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
		CallbackQueryID: update.CallbackQuery.ID,
	})

	kb := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{Text: "Сегодня", CallbackData: newsCallbackToday},
				{Text: "За неделю", CallbackData: newsCallbackWeek},
			},
			{
				{Text: "За месяц", CallbackData: newsCallbackMonth},
				{Text: "Все новости", CallbackData: newsCallbackAll},
			},
		},
	}

	_, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      update.CallbackQuery.Message.Message.Chat.ID,
		Text:        "Выберите период:",
		ReplyMarkup: kb,
	})
	if err != nil && h.log != nil {
		h.log.Error(
			"failed to send news period menu",
			slog.Any("error", err),
		)
	}
}

// NewsPeriodCallback загружает и отправляет новости за выбранный период.
func (h *Handler) NewsPeriodCallback(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}

	_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
		CallbackQueryID: update.CallbackQuery.ID,
	})

	chatID := update.CallbackQuery.Message.Message.Chat.ID
	from, to, periodLabel := newsPeriod(update.CallbackQuery.Data)

	news, err := h.repo.GetNews(ctx, from, to)
	if err != nil {
		if h.log != nil {
			h.log.Error(
				"failed to load news",
				slog.String("period", update.CallbackQuery.Data),
				slog.Any("error", err),
			)
		}

		h.sendText(ctx, b, chatID, "Не удалось загрузить новости. Попробуйте позже.")
		return
	}

	if len(news) == 0 {
		h.sendText(ctx, b, chatID, "📰 За выбранный период новостей пока нет.")
		return
	}

	for _, text := range formatNewsMessages(periodLabel, news) {
		h.sendText(ctx, b, chatID, text)
	}
}

func (h *Handler) sendText(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	text string,
) {
	if _, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatID,
		Text:   text,
	}); err != nil && h.log != nil {
		h.log.Error(
			"failed to send telegram message",
			slog.Int64("chat_id", chatID),
			slog.Any("error", err),
		)
	}
}

// newsPeriod вычисляет границы выбранного периода.
func newsPeriod(callbackData string) (from *time.Time, to *time.Time, label string) {
	now := time.Now()

	switch callbackData {
	case newsCallbackToday:
		start := time.Date(
			now.Year(), now.Month(), now.Day(),
			0, 0, 0, 0, now.Location(),
		)
		return &start, nil, "Новости за сегодня"

	case newsCallbackWeek:
		start := time.Date(
			now.Year(), now.Month(), now.Day(),
			0, 0, 0, 0, now.Location(),
		).AddDate(0, 0, -6)
		return &start, nil, "Новости за неделю"

	case newsCallbackMonth:
		start := time.Date(
			now.Year(), now.Month(), now.Day(),
			0, 0, 0, 0, now.Location(),
		).AddDate(0, -1, 0)
		return &start, nil, "Новости за месяц"

	default:
		return nil, nil, "Все новости"
	}
}

// formatNewsMessages форматирует новости и разбивает их на сообщения,
// не превышающие лимит Telegram.
func formatNewsMessages(header string, news []domain.News) []string {
	blocks := make([]string, 0, len(news))
	for _, item := range news {
		block := fmt.Sprintf(
			"📰 %s\n%s\n%s",
			item.Title,
			item.Description,
			item.CreatedAt.Format("02.01.2006 15:04"),
		)
		blocks = append(blocks, block)
	}

	var (
		messages   []string
		current    strings.Builder
		currentLen int
	)

	// Оставляем место под заголовок и разделитель перед ним.
	bodyLimit := maxTelegramMessageLength - utf8.RuneCountInString(header) - 2
	if bodyLimit <= 0 {
		return []string{header}
	}

	for _, block := range blocks {
		blockLen := utf8.RuneCountInString(block)

		separator := 0
		if currentLen > 0 {
			separator = 2
		}

		if currentLen+separator+blockLen <= bodyLimit {
			if currentLen > 0 {
				current.WriteString("\n\n")
				currentLen += 2
			}

			current.WriteString(block)
			currentLen += blockLen
			continue
		}

		if currentLen > 0 {
			messages = append(messages, withHeader(header, current.String()))
			current.Reset()
			currentLen = 0
		}

		if blockLen <= bodyLimit {
			current.WriteString(block)
			currentLen = blockLen
			continue
		}

		// Слишком длинная новость — режем по символам, чтобы не
		// повредить UTF-8 и соблюсти лимит Telegram.
		for _, chunk := range splitText(block, bodyLimit) {
			messages = append(messages, withHeader(header, chunk))
		}
	}

	if currentLen > 0 {
		messages = append(messages, withHeader(header, current.String()))
	}

	return messages
}

func withHeader(header, body string) string {
	return header + "\n\n" + body
}

func splitText(text string, limit int) []string {
	if limit <= 0 {
		limit = 1
	}

	runes := []rune(text)
	if len(runes) <= limit {
		return []string{text}
	}

	chunks := make([]string, 0, (len(runes)+limit-1)/limit)
	for len(runes) > 0 {
		size := limit
		if len(runes) < size {
			size = len(runes)
		}

		chunks = append(chunks, string(runes[:size]))
		runes = runes[size:]
	}

	return chunks
}
