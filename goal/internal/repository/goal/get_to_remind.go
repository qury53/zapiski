package repository

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/goal/internal/domain"
)

const remindBatchSize = 100

// GetToRemind возвращает цели, время напоминания которых уже наступило.
// Цели без привязанного Telegram-чата пропускаем: отправить им всё равно некуда.
func (r *GoalRepository) GetToRemind(
	ctx context.Context,
) ([]domain.GoalRemind, error) {
	const query = `
		SELECT
			g.id,
			g.user_id,
			u.telegram_chat_id,
			g.title,
			g.remind_at
		FROM zapiski.goals g
		JOIN zapiski.users u ON u.id = g.user_id
		WHERE g.reminder = TRUE
			AND g.completed = FALSE
			AND g.deleted_at IS NULL
			AND g.remind_at IS NOT NULL
			AND g.remind_at <= now()
			AND g.reminder_sent_at IS NULL
			AND u.telegram_chat_id IS NOT NULL
			AND u.telegram_chat_id > 0
		ORDER BY g.remind_at
		LIMIT $1;
	`

	rows, err := r.pool.Query(ctx, query, remindBatchSize)
	if err != nil {
		return nil, fmt.Errorf("get goals to remind: %w", err)
	}
	defer rows.Close()

	reminders := make([]domain.GoalRemind, 0, remindBatchSize)

	for rows.Next() {
		var reminder domain.GoalRemind
		if err := rows.Scan(
			&reminder.GoalID,
			&reminder.UserID,
			&reminder.TelegramChatID,
			&reminder.Title,
			&reminder.RemindAt,
		); err != nil {
			return nil, fmt.Errorf("scan goal to remind: %w", err)
		}

		reminders = append(reminders, reminder)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("goals to remind rows: %w", err)
	}

	return reminders, nil
}
