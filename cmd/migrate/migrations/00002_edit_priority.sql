-- +goose Up

ALTER TABLE tasks
DROP CONSTRAINT tasks_priority_check;

ALTER TABLE tasks
ADD CONSTRAINT tasks_priority_check
CHECK (priority = 0 OR priority BETWEEN 1 AND 5);


-- +goose Down

ALTER TABLE tasks
DROP CONSTRAINT tasks_priority_check;

ALTER TABLE tasks
ADD CONSTRAINT tasks_priority_check
CHECK (priority BETWEEN 1 AND 5);
