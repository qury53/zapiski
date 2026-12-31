package payment

import "time"

const (
	Exchange   = "payments.events"
	RoutingKey = "payment.succeeded"
	Queue      = "agent.payments"
	UserQueue  = "user.payments"
	DLX        = "payments.dlx"
	DLQ        = "agent.payments.dlq"
)

type PaymentSucceeded struct {
	EventID                 string    `json:"event_id"`
	EventType               string    `json:"event_type"`
	Version                 int       `json:"version"`
	OccurredAt              time.Time `json:"occurred_at"`
	UserID                  int64     `json:"user_id"`
	TelegramUserID          int64     `json:"telegram_user_id"`
	TelegramPaymentChargeID string    `json:"telegram_payment_charge_id"`
	Amount                  int64     `json:"amount"`
	Currency                string    `json:"currency"`
	Plan                    string    `json:"plan"`
	SubscriptionDays        int       `json:"subscription_days"`
}
