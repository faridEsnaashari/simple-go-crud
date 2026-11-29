-- +goose Up
ALTER TABLE payments ADD COLUMN paid_at DATETIME NULL;

-- +goose Down
ALTER TABLE payments DROP COLUMN paid_at;
