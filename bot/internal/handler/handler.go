package handler

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/qury53/GC_learn/bot/internal/core/domain"
	"github.com/qury53/GC_learn/bot/internal/repository"
	"github.com/qury53/GC_learn/platform/logger"
)

type TelegramRepository interface {
	ConfirmTelegramCode(
		ctx context.Context,
		telegramID int64,
		chatID int64,
		code string,
	) error
	GetUserIDByTelegramID(ctx context.Context, telegramID int64) (int64, error)
	GetNews(ctx context.Context, from *time.Time, to *time.Time) ([]domain.News, error)
}

type Handler struct {
	repo      TelegramRepository
	publisher PaymentPublisher
	log       *logger.Logger
}

func NewHandler(
	repo TelegramRepository,
	publisher PaymentPublisher,
	log *logger.Logger,
) *Handler {
	return &Handler{repo: repo, publisher: publisher, log: log}
}

func (h *Handler) BaseHandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.PreCheckoutQuery != nil {
		h.PreCheckoutHandler(ctx, b, update)
		return
	}

	if update.Message == nil {
		return
	}

	if update.Message.SuccessfulPayment != nil {
		h.SuccessfulPaymentHandler(ctx, b, update)
		return
	}

	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   "напишите /start для старта",
	})
}

func (h *Handler) MenuHandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	kb := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{Text: "📰 Новости", CallbackData: "btn_news"},
				{Text: "✅ Подтвердить аккаунт", CallbackData: "btn_verify"},
			},
			{
				{Text: "⭐ Оплатить подписку", CallbackData: "btn_subscribe"},
			},
		},
	}

	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      update.Message.Chat.ID,
		Text:        "Выберите нужное действие:",
		ReplyMarkup: kb,
	})
}

func (h *Handler) VerifyCallback(ctx context.Context, b *bot.Bot, update *models.Update) {
	b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
		CallbackQueryID: update.CallbackQuery.ID,
		Text:            "Введите код из личного кабинета",
	})

	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.CallbackQuery.Message.Message.Chat.ID,
		Text:   "Отправьте код подтверждения (6 цифр), который показан на сайте.",
	})
}

func (h *Handler) VerifyCodeHandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	message := update.Message
	if message == nil || message.From == nil {
		return
	}

	if message.Chat.Type != models.ChatTypePrivate {
		b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: message.Chat.ID,
			Text:   "Подтвердить аккаунт можно только в личном чате с ботом.",
		})

		return
	}

	code := strings.TrimSpace(message.Text)

	err := h.repo.ConfirmTelegramCode(
		ctx,
		message.From.ID,
		message.Chat.ID,
		code,
	)

	var text string
	switch {
	case err == nil:
		text = "✅ Аккаунт подтверждён! Telegram привязан к вашему профилю."
	case errors.Is(err, repository.ErrInvalidCode):
		text = "❌ Неверный код. Проверьте код на сайте и попробуйте снова."
	case errors.Is(err, repository.ErrCodeExpired):
		text = "⌛ Код истёк. Получите новый код на сайте."
	case errors.Is(err, repository.ErrTelegramAlreadyLinked):
		text = "⚠️ Этот Telegram уже привязан к другому аккаунту."
	default:
		if h.log != nil {
			h.log.Error(
				"failed to confirm telegram verification code",
				slog.Int64("telegram_id", message.From.ID),
				slog.Any("error", err),
			)
		}

		text = "Не удалось подтвердить аккаунт. Попробуйте позже."
	}

	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: message.Chat.ID,
		Text:   text,
	})
}
