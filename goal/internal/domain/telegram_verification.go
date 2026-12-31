package domain

import "time"

// TelegramVerification — одноразовый код привязки Telegram к пользователю.
type TelegramVerification struct {
	Code      string
	ExpiresAt time.Time
}
