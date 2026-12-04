CREATE TYPE zapiski.quiz_source AS ENUM ('note', 'document');

CREATE TYPE zapiski.document_status AS ENUM ('pending', 'ready', 'failed');

CREATE TABLE zapiski.documents (
    id             bigserial PRIMARY KEY,
    user_id        bigint NOT NULL
        REFERENCES zapiski.users(id)
        ON DELETE CASCADE,
    filename       text NOT NULL CHECK (length(btrim(filename)) > 0),
    mime_type      text NOT NULL CHECK (length(btrim(mime_type)) > 0),
    size_bytes     bigint NOT NULL CHECK (size_bytes >= 0),
    content_hash   text,
    extracted_text text,
    status         zapiski.document_status NOT NULL DEFAULT 'pending',
    error          text,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    deleted_at     timestamptz
);

CREATE UNIQUE INDEX documents_user_hash_uniq
    ON zapiski.documents (user_id, content_hash)
    WHERE content_hash IS NOT NULL AND deleted_at IS NULL;

CREATE INDEX documents_user_created_idx
    ON zapiski.documents (user_id, created_at DESC)
    WHERE deleted_at IS NULL;

CREATE INDEX documents_pending_idx
    ON zapiski.documents (created_at)
    WHERE status = 'pending' AND deleted_at IS NULL;

CREATE TYPE zapiski.quiz_status AS ENUM ('pending', 'ready', 'failed');
CREATE TYPE zapiski.quiz_difficulty AS ENUM ('easy', 'medium', 'hard');

CREATE TABLE zapiski.quizzes (
    id             bigserial PRIMARY KEY,
    user_id        bigint NOT NULL
        REFERENCES zapiski.users(id)
        ON DELETE CASCADE,
    source         zapiski.quiz_source NOT NULL,
    note_id        bigint
        REFERENCES zapiski.notes(id)
        ON DELETE SET NULL,
    document_id    bigint
        REFERENCES zapiski.documents(id)
        ON DELETE SET NULL,
    title          text NOT NULL DEFAULT '',
    difficulty     zapiski.quiz_difficulty NOT NULL DEFAULT 'medium',
    additions      text,
    status         zapiski.quiz_status NOT NULL DEFAULT 'pending',
    error          text,
    question_count int NOT NULL DEFAULT 0 CHECK (question_count >= 0),
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    deleted_at     timestamptz,

    -- source фиксирует происхождение, а note_id/document_id могут стать NULL
    -- после жёсткого удаления источника (ON DELETE SET NULL).
    CONSTRAINT quiz_source_check CHECK (
        (source = 'note'     AND document_id IS NULL) OR
        (source = 'document' AND note_id IS NULL)
    )
);

CREATE INDEX quizzes_user_created_idx
    ON zapiski.quizzes (user_id, created_at DESC)
    WHERE deleted_at IS NULL;

CREATE INDEX quizzes_pending_idx
    ON zapiski.quizzes (created_at)
    WHERE status = 'pending' AND deleted_at IS NULL;

CREATE INDEX quizzes_note_idx
    ON zapiski.quizzes (note_id)
    WHERE note_id IS NOT NULL;

CREATE INDEX quizzes_document_idx
    ON zapiski.quizzes (document_id)
    WHERE document_id IS NOT NULL;

CREATE TYPE zapiski.quiz_question_type AS ENUM (
    'single_choice',
    'multiple_choice',
    'true_false',
    'short_answer'
);

CREATE TABLE zapiski.quiz_questions (
    id           bigserial PRIMARY KEY,
    quiz_id      bigint NOT NULL
        REFERENCES zapiski.quizzes(id)
        ON DELETE CASCADE,
    position     int NOT NULL CHECK (position >= 0),
    type         zapiski.quiz_question_type NOT NULL,
    prompt       text NOT NULL CHECK (length(btrim(prompt)) > 0),
    explanation  text,
    points       int NOT NULL DEFAULT 1 CHECK (points > 0),
    source_page  int CHECK (source_page IS NULL OR source_page > 0),
    source_quote text,
    created_at   timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT quiz_questions_position_uniq UNIQUE (quiz_id, position)
);

CREATE TABLE zapiski.quiz_options (
    id          bigserial PRIMARY KEY,
    question_id bigint NOT NULL
        REFERENCES zapiski.quiz_questions(id)
        ON DELETE CASCADE,
    position    int NOT NULL CHECK (position >= 0),
    text        text NOT NULL CHECK (length(btrim(text)) > 0),
    is_correct  boolean NOT NULL DEFAULT false,

    CONSTRAINT quiz_options_position_uniq UNIQUE (question_id, position)
);

CREATE INDEX quiz_options_correct_idx
    ON zapiski.quiz_options (question_id)
    WHERE is_correct;

CREATE TABLE zapiski.quiz_short_answers (
    question_id      bigint PRIMARY KEY
        REFERENCES zapiski.quiz_questions(id)
        ON DELETE CASCADE,
    correct_text     text NOT NULL CHECK (length(btrim(correct_text)) > 0),
    accepted_answers text[] NOT NULL DEFAULT '{}',
    case_sensitive   boolean NOT NULL DEFAULT false
);

CREATE TYPE zapiski.quiz_attempt_status AS ENUM ('in_progress', 'submitted', 'abandoned');

CREATE TABLE zapiski.quiz_attempts (
    id            bigserial PRIMARY KEY,
    quiz_id       bigint NOT NULL
        REFERENCES zapiski.quizzes(id)
        ON DELETE CASCADE,
    user_id       bigint NOT NULL
        REFERENCES zapiski.users(id)
        ON DELETE CASCADE,
    status        zapiski.quiz_attempt_status NOT NULL DEFAULT 'in_progress',
    started_at    timestamptz NOT NULL DEFAULT now(),
    finished_at   timestamptz,
    earned_points int CHECK (earned_points IS NULL OR earned_points >= 0),
    max_points    int CHECK (max_points IS NULL OR max_points >= 0),
    score_percent numeric(5,2) CHECK (score_percent IS NULL OR score_percent BETWEEN 0 AND 100),
    created_at    timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT quiz_attempts_submitted_check CHECK (
        status <> 'submitted'
        OR (
            finished_at IS NOT NULL
            AND earned_points IS NOT NULL
            AND max_points IS NOT NULL
            AND score_percent IS NOT NULL
        )
    )
);

CREATE UNIQUE INDEX quiz_attempts_one_active_idx
    ON zapiski.quiz_attempts (quiz_id, user_id)
    WHERE status = 'in_progress';

CREATE INDEX quiz_attempts_user_created_idx
    ON zapiski.quiz_attempts (user_id, created_at DESC);

CREATE INDEX quiz_attempts_quiz_created_idx
    ON zapiski.quiz_attempts (quiz_id, created_at DESC);

CREATE TABLE zapiski.quiz_answers (
    id                  bigserial PRIMARY KEY,
    attempt_id          bigint NOT NULL
        REFERENCES zapiski.quiz_attempts(id)
        ON DELETE CASCADE,
    question_id         bigint NOT NULL
        REFERENCES zapiski.quiz_questions(id)
        ON DELETE CASCADE,
    selected_option_ids bigint[] NOT NULL DEFAULT '{}',
    text_answer         text,
    is_correct          boolean NOT NULL,
    points_awarded      int NOT NULL DEFAULT 0 CHECK (points_awarded >= 0),
    answered_at         timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT quiz_answers_attempt_question_uniq UNIQUE (attempt_id, question_id)
);
