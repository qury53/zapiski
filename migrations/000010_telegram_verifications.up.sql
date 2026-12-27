CREATE TABLE zapiski.telegram_verifications (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES zapiski.users(id) ON DELETE CASCADE,
    telegram_id BIGINT NOT NULL CHECK (telegram_id > 0),
    code VARCHAR(6) NOT NULL CHECK (code ~ '^[0-9]{6}$'),
    expires_at TIMESTAMPTZ NOT NULL,
    confirmed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX telegram_verifications_user_active_idx
    ON zapiski.telegram_verifications (user_id)
    WHERE confirmed_at IS NULL;

CREATE INDEX telegram_verifications_lookup_idx
    ON zapiski.telegram_verifications (telegram_id, code)
    WHERE confirmed_at IS NULL;
