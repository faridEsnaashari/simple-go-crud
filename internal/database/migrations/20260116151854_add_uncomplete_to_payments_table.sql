-- +goose Up
ALTER TABLE payments
  ADD COLUMN uncompelete_payment_id BIGINT UNSIGNED NULL,
  ADD CONSTRAINT fk_payments_uncomplete_payment_id FOREIGN KEY (uncompelete_payment_id) REFERENCES uncomplete_payments (id);

-- +goose Down
ALTER TABLE payments DROP FOREIGN KEY fk_payments_uncomplete_payment_id;

ALTER TABLE payments DROP COLUMN uncompelete_payment_id;
