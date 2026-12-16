-- +goose Up
ALTER TABLE user_invitations
    ADD COLUMN expiry TIMESTAMP(0) WITH TIME ZONE NOT NULL;

-- +goose Down
ALTER TABLE user_invitations
    DROP COLUMN expiry;
