DROP INDEX IF EXISTS zapiski.idx_goals_due_reminders;

ALTER TABLE zapiski.goals
    DROP COLUMN IF EXISTS reminder_sent_at;

DROP INDEX IF EXISTS zapiski.users_telegram_chat_id_idx;

ALTER TABLE zapiski.users
    DROP COLUMN IF EXISTS telegram_chat_id;
