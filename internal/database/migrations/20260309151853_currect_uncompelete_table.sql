-- +goose Up
ALTER TABLE payments CHANGE uncompelete_payment_id uncomplete_payment_id BIGINT UNSIGNED NULL DEFAULT NULL;

-- +goose Down
ALTER TABLE payments CHANGE uncomplete_payment_id uncompelete_payment_id BIGINT UNSIGNED NULL DEFAULT NULL;
