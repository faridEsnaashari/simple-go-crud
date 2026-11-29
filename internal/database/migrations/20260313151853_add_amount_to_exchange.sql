-- +goose Up
ALTER TABLE exchanges ADD COLUMN to_amount BIGINT UNSIGNED NOT NULL;

ALTER TABLE exchanges CHANGE amount from_amount BIGINT UNSIGNED NOT NULL;

-- +goose Down
ALTER TABLE exchanges CHANGE from_amount amount BIGINT UNSIGNED NOT NULL;

ALTER TABLE exchanges DROP COLUMN to_amount;
