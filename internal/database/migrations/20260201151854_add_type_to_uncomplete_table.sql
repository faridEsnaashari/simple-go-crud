-- +goose Up
ALTER TABLE uncomplete_payments ADD COLUMN type VARCHAR(255) NOT NULL;

-- +goose Down
ALTER TABLE uncomplete_payments DROP COLUMN type;
