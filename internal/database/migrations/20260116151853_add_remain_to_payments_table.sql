-- +goose Up
ALTER TABLE payments ADD COLUMN remain BIGINT UNSIGNED NULL;

-- +goose Down
ALTER TABLE payments DROP COLUMN remain;
