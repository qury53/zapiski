CREATE TYPE zapiski.quiz_source AS ENUM ('note', 'document', 'manual');
CREATE TYPE zapiski.quiz_status AS ENUM ('unspecified', 'pending', 'ready', 'failed');
CREATE TYPE zapiski.quiz_difficulty AS ENUM ('unspecified', 'easy', 'medium', 'hard');
CREATE TYPE zapiski.question_type AS ENUM ('unspecified', 'single-choice', 'multiple-choice', 'true-false', 'short-answer');
CREATE TYPE zapiski.attempt_status AS ENUM ('unspecified', 'in-progress', 'submitted', 'abandoned');

CREATE TABLE zapiski.quizzes (
    id             bigserial PRIMARY KEY,
    user_id        bigint NOT NULL REFERENCES zapiski.users(id),
    note_id        bigint REFERENCES zapiski.notes(id),
    document_id    bigint REFERENCES zapiski.documents(id),
    version        bigint NOT NULL DEFAULT 1,
    source         zapiski.quiz_source NOT NULL DEFAULT 'manual',
    status         zapiski.quiz_status NOT NULL DEFAULT 'unspecified',
    title          text NOT NULL,
    difficulty     zapiski.quiz_difficulty NOT NULL DEFAULT 'unspecified',
    question_count integer NOT NULL DEFAULT 0,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT quizzes_source_ref_check CHECK (
        (source = 'note'     AND note_id IS NOT NULL AND document_id IS NULL) OR
        (source = 'document' AND document_id IS NOT NULL AND note_id IS NULL) OR
        (source = 'manual'   AND note_id IS NULL AND document_id IS NULL)
    )
);
CREATE TABLE zapiski.questions (
    question_id bigserial PRIMARY KEY,
    quiz_id     bigint NOT NULL REFERENCES zapiski.quizzes(id) ON DELETE CASCADE,
    position    integer NOT NULL,
    type        zapiski.question_type NOT NULL DEFAULT 'unspecified',
    quest       text NOT NULL,
    points      integer NOT NULL DEFAULT 1 CHECK (points > 0),
    UNIQUE (quiz_id, position)
);

CREATE TABLE zapiski.options (
    option_id   bigserial PRIMARY KEY,
    question_id bigint NOT NULL REFERENCES zapiski.questions(question_id) ON DELETE CASCADE,
    position    integer NOT NULL,
    answer      text NOT NULL,
    is_correct  boolean NOT NULL DEFAULT false,
    UNIQUE (question_id, position)
);

CREATE TABLE zapiski.attempts (
    attempt_id     bigserial PRIMARY KEY,
    user_id        bigint NOT NULL REFERENCES zapiski.users(id),
    quiz_id        bigint NOT NULL REFERENCES zapiski.quizzes(id),
    status         zapiski.attempt_status NOT NULL DEFAULT 'in-progress',
    started_at     timestamptz NOT NULL DEFAULT now(),
    finished_at    timestamptz,
    earned_points  integer,
    max_points     integer,
    scored_percent numeric(5,2) CHECK (scored_percent BETWEEN 0 AND 100),

    CONSTRAINT attempts_finish_check CHECK (finished_at IS NULL OR finished_at >= started_at),
    CONSTRAINT attempts_points_check CHECK (
        (earned_points IS NULL AND max_points IS NULL) OR
        (earned_points IS NOT NULL AND max_points IS NOT NULL AND earned_points BETWEEN 0 AND max_points)
    )
);


CREATE TABLE zapiski.attempt_answers (
    attempt_id     bigint NOT NULL REFERENCES zapiski.attempts(attempt_id) ON DELETE CASCADE,
    question_id    bigint NOT NULL REFERENCES zapiski.questions(question_id),
    text_answer    text,
    is_correct     boolean,
    points_awarded integer,
    PRIMARY KEY (attempt_id, question_id),
    CONSTRAINT answers_grade_check CHECK (
        (is_correct IS NULL AND points_awarded IS NULL) OR
        (is_correct IS NOT NULL AND points_awarded IS NOT NULL)
    )
);


CREATE TABLE zapiski.attempt_selected_options (
    attempt_id  bigint NOT NULL,
    question_id bigint NOT NULL,
    option_id   bigint NOT NULL,
    PRIMARY KEY (attempt_id, question_id, option_id),
    FOREIGN KEY (attempt_id, question_id) REFERENCES zapiski.attempt_answers(attempt_id, question_id) ON DELETE CASCADE,
    FOREIGN KEY (option_id) REFERENCES zapiski.options(option_id)
);