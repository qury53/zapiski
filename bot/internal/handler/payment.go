package handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/qury53/GC_learn/bot/internal/repository"
	"shared/pkg/events/payment"
)

const (
	paymentCurrency   = "XTR"
	subscriptionPlan  = "subscription_30d"
	subscriptionDays  = 30
	subscriptionStars = 499
)

type PaymentPublisher interface {
	PublishPayment(ctx context.Context, msg payment.PaymentSucceeded) error
}

// NoopPaymentPublisher используется, когда RabbitMQ отключён.
type NoopPaymentPublisher struct{}

func (NoopPaymentPublisher) PublishPayment(
	_ context.Context,
	_ payment.PaymentSucceeded,
) error {
	return nil
}

func (h *Handler) SubscribeCallback(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}

	_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
		CallbackQueryID: update.CallbackQuery.ID,
	})

	chatID := update.CallbackQuery.Message.Message.Chat.ID
	telegramID := update.CallbackQuery.From.ID

	if _, err := h.repo.GetUserIDByTelegramID(ctx, telegramID); err != nil {
		if errors.Is(err, repository.ErrTelegramNotLinked) {
			b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID: chatID,
				Text:   "Сначала привяжите Telegram к аккаунту: укажите Telegram ID на сайте на странице «Цели», получите код и отправьте его сюда.",
			})
			return
		}

		if h.log != nil {
			h.log.Error(
				"failed to check telegram account before payment",
				slog.Int64("telegram_id", telegramID),
				slog.Any("error", err),
			)
		}

		b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatID,
			Text:   "Не удалось проверить аккаунт. Попробуйте позже.",
		})
		return
	}

	_, err := b.SendInvoice(ctx, &bot.SendInvoiceParams{
		ChatID: chatID,
		Title: fmt.Sprintf(
			"Подписка Zapiski на %d дней",
			subscriptionDays,
		),
		Description: fmt.Sprintf(
			"Подписка на %d дней за %d Telegram Stars.",
			subscriptionDays,
			subscriptionStars,
		),
		Payload:  subscriptionPlan,
		Currency: paymentCurrency,
		Prices: []models.LabeledPrice{
			{
				Label: fmt.Sprintf(
					"Подписка на %d дней",
					subscriptionDays,
				),
				Amount: subscriptionStars,
			},
		},
	})
	if err != nil {
		if h.log != nil {
			h.log.Error(
				"failed to send telegram stars invoice",
				slog.Int64("chat_id", chatID),
				slog.Any("error", err),
			)
		}

		b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatID,
			Text:   "Не удалось создать счёт. Попробуйте позже.",
		})
	}
}

func (h *Handler) PreCheckoutHandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	query := update.PreCheckoutQuery
	if query == nil {
		return
	}

	ok := query.Currency == paymentCurrency &&
		query.TotalAmount == subscriptionStars &&
		query.InvoicePayload == subscriptionPlan

	params := &bot.AnswerPreCheckoutQueryParams{
		PreCheckoutQueryID: query.ID,
		OK:                 ok,
	}
	if !ok {
		params.ErrorMessage = "Неверные параметры счёта. Создайте новый счёт в меню бота."
	}

	if _, err := b.AnswerPreCheckoutQuery(ctx, params); err != nil && h.log != nil {
		h.log.Error(
			"failed to answer pre-checkout query",
			slog.String("query_id", query.ID),
			slog.Any("error", err),
		)
	}
}

func (h *Handler) SuccessfulPaymentHandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	message := update.Message
	if message == nil || message.SuccessfulPayment == nil {
		return
	}

	successfulPayment := message.SuccessfulPayment
	chatID := message.Chat.ID

	if successfulPayment.Currency != paymentCurrency ||
		successfulPayment.TotalAmount != subscriptionStars ||
		successfulPayment.InvoicePayload != subscriptionPlan {
		if h.log != nil {
			h.log.Error(
				"unexpected telegram payment",
				slog.Int64("chat_id", chatID),
				slog.String("currency", successfulPayment.Currency),
				slog.Int("amount", successfulPayment.TotalAmount),
				slog.String("payload", successfulPayment.InvoicePayload),
			)
		}

		b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatID,
			Text:   "Оплата получена, но параметры платежа не совпали. Напишите в поддержку.",
		})
		return
	}

	var telegramUserID int64
	if message.From != nil {
		telegramUserID = message.From.ID
	}

	var userID int64
	if id, err := h.repo.GetUserIDByTelegramID(ctx, telegramUserID); err == nil {
		userID = id
	} else if h.log != nil {
		h.log.Warn(
			"paid telegram user is not linked to site account",
			slog.Int64("telegram_id", telegramUserID),
			slog.Any("error", err),
		)
	}

	event := payment.PaymentSucceeded{
		EventID:                 successfulPayment.TelegramPaymentChargeID,
		EventType:               payment.RoutingKey,
		Version:                 1,
		OccurredAt:              time.Now().UTC(),
		UserID:                  userID,
		TelegramUserID:          telegramUserID,
		TelegramPaymentChargeID: successfulPayment.TelegramPaymentChargeID,
		Amount:                  int64(successfulPayment.TotalAmount),
		Currency:                successfulPayment.Currency,
		Plan:                    subscriptionPlan,
		SubscriptionDays:        subscriptionDays,
	}

	if err := h.publisher.PublishPayment(ctx, event); err != nil && h.log != nil {
		h.log.Error(
			"failed to publish payment succeeded event",
			slog.Int64("telegram_id", telegramUserID),
			slog.String("charge_id", successfulPayment.TelegramPaymentChargeID),
			slog.Any("error", err),
		)
	}

	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatID,
		Text: fmt.Sprintf(
			"✅ Оплата прошла! Подписка на %d дней оформлена.",
			subscriptionDays,
		),
	})
}
