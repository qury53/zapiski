CREATE TABLE zapiski.chat_documents (
    chat_id     bigint NOT NULL
        REFERENCES zapiski.chats(id)
        ON DELETE CASCADE,
    document_id bigint NOT NULL
        REFERENCES zapiski.documents(id)
        ON DELETE CASCADE,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (chat_id, document_id)
);

CREATE INDEX chat_documents_chat_created_idx
    ON zapiski.chat_documents (chat_id, created_at ASC);
