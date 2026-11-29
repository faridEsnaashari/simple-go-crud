-- +goose Up
ALTER TABLE incomes ADD COLUMN remain BIGINT UNSIGNED NULL;

-- +goose Down
ALTER TABLE incomes DROP COLUMN remain;
