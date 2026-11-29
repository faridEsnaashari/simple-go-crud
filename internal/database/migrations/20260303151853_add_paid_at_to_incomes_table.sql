-- +goose Up
ALTER TABLE incomes ADD COLUMN paid_at DATETIME NULL;

-- +goose Down
ALTER TABLE incomes DROP COLUMN paid_at;
