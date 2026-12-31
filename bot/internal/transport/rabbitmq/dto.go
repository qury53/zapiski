package rabbitmq

import "time"

const (
	GoalExchange        = "goals.events"
	GoalQueue           = "goal.reminders"
	RoutingGoalReminder = "goal.reminder"
)

// ReminderDue — самодостаточное событие для отправки напоминания.
// Consumer не ходит в goal за деталями цели.
type ReminderDue struct {
	EventID        string    `json:"event_id"`
	GoalID         int64     `json:"goal_id"`
	UserID         int64     `json:"user_id"`
	TelegramChatID int64     `json:"telegram_chat_id"`
	Title          string    `json:"title"`
	RemindAt       time.Time `json:"remind_at"`
}
