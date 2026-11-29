-- +goose Up
ALTER TABLE accounts ADD COLUMN unit VARCHAR(255) NOT NULL;

-- +goose Down
ALTER TABLE accounts DROP COLUMN unit;
