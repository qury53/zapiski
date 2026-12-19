ALTER TABLE zapiski.users
    ADD COLUMN telegram_chat_id BIGINT;

CREATE UNIQUE INDEX users_telegram_chat_id_idx
    ON zapiski.users (telegram_chat_id)
    WHERE telegram_chat_id IS NOT NULL;

ALTER TABLE zapiski.goals
    ADD COLUMN reminder_sent_at TIMESTAMPTZ;

CREATE INDEX idx_goals_due_reminders
    ON zapiski.goals (remind_at)
    WHERE reminder = TRUE
      AND completed = FALSE
      AND deleted_at IS NULL
      AND reminder_sent_at IS NULL;
