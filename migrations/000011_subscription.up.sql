ALTER TABLE zapiski.users 
ADD COLUMN subscription TIMESTAMPTZ;

CREATE INDEX idx_users_subscription ON zapiski.users (subscription)
WHERE subscription IS NOT NULL;
