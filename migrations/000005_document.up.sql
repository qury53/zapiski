CREATE TYPE zapiski.document_status AS ENUM ('pending', 'ready', 'failed');

CREATE TABLE zapiski.documents (
    id             bigserial PRIMARY KEY,
    user_id        bigint NOT NULL
        REFERENCES zapiski.users(id)
        ON DELETE CASCADE,
    filename       text NOT NULL CHECK (length(btrim(filename)) > 0),
    mime_type      text NOT NULL CHECK (length(btrim(mime_type)) > 0),
    size_bytes     bigint NOT NULL CHECK (size_bytes >= 0),
    extracted_text text,
    status         zapiski.document_status NOT NULL DEFAULT 'pending',
    error          text,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    deleted_at     timestamptz
);

CREATE INDEX documents_user_created_idx
    ON zapiski.documents (user_id, created_at DESC)
    WHERE deleted_at IS NULL;
