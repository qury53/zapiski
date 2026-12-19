CREATE TABLE zapiski.goals (
  id bigserial PRIMARY KEY,
  version BIGINT NOT NULL DEFAULT 1,
  parent_id BIGINT,
  user_id BIGINT NOT NULL REFERENCES zapiski.users(id) ON DELETE CASCADE,
  title VARCHAR(100) NOT NULL CHECK(char_length(goals.title) BETWEEN 1 AND 100),
  description VARCHAR(2500) CHECK(char_length(goals.description) BETWEEN 1 AND 2500),
  completed BOOL NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  deleted_at TIMESTAMPTZ,
  reminder BOOL NOT NULL DEFAULT FALSE,
  remind_at TIMESTAMPTZ,
  CHECK (
    (reminder = FALSE AND remind_at is NULL)
    OR 
    (reminder = TRUE AND remind_at IS NOT NULL)
  )
);
-- 1. Быстрый поиск всех невыполненных и неудаленных целей пользователя
CREATE INDEX idx_goals_user_active 
ON zapiski.goals (user_id) 
WHERE deleted_at IS NULL AND completed = FALSE;

-- 2. Быстрый поиск ближайших напоминаний для фонового воркера
CREATE INDEX idx_goals_reminders 
ON zapiski.goals (remind_at) 
WHERE reminder = TRUE AND deleted_at IS NULL AND completed = FALSE;
