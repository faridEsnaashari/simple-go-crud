-- +goose Up
ALTER TABLE incomes
  ADD COLUMN uncomplete_payment_id BIGINT UNSIGNED NULL,
  ADD CONSTRAINT fk_incomes_uncomplete_payment_id FOREIGN KEY (uncomplete_payment_id) REFERENCES uncomplete_payments (id);

-- +goose Down
ALTER TABLE incomes DROP FOREIGN KEY fk_incomes_uncomplete_payment_id;

ALTER TABLE incomes DROP COLUMN uncomplete_payment_id;
