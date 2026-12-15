-- +goose Up
-- +goose StatementBegin

ALTER TABLE tasks
ADD CONSTRAINT fk_tasks_user
FOREIGN KEY (user_id)
REFERENCES users(id)
ON DELETE CASCADE
ON UPDATE CASCADE;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE tasks
DROP CONSTRAINT IF EXISTS fk_tasks_user;

-- +goose StatementEnd
