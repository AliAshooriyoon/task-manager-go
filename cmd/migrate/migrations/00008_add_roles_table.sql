-- +goose Up
CREATE TABLE IF NOT EXISTS roles (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    level INT NOT NULL DEFAULT 0,
    description TEXT
);

INSERT INTO roles (name, description, level)
VALUES
    ('user', 'A user can create tasks ', 1),
    ('moderator', 'A moderator can update other users tasks', 2),
    ('admin', 'An admin can update and delete other users tasks', 3);

-- +goose Down
DROP TABLE IF EXISTS roles;
