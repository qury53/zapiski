ALTER TABLE zapiski.users
DROP COLUMN IF EXISTS subscription;

DROP INDEX IF EXISTS zapiski.idx_users_subscription;
