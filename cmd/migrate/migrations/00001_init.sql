-- +goose Up

CREATE TABLE tasks (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL DEFAULT '',

    priority SMALLINT NOT NULL DEFAULT 0
        CHECK (priority BETWEEN 1 AND 5),

    tags TEXT[] NOT NULL DEFAULT '{}',

    user_id BIGINT NOT NULL,

    date TIMESTAMPTZ NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index for retrieving a user's tasks
CREATE INDEX idx_tasks_user_id
    ON tasks (user_id);

-- Index for sorting tasks by date
CREATE INDEX idx_tasks_user_date
    ON tasks (user_id, date);

-- Index for searching tags
CREATE INDEX idx_tasks_tags
    ON tasks USING GIN (tags);


-- +goose Down

DROP TABLE tasks;

