-- +goose Up
ALTER TABLE incomes DROP FOREIGN KEY fk_incomes_depositor_id;

ALTER TABLE incomes DROP COLUMN depositor_id;

-- +goose Down
ALTER TABLE incomes
  ADD COLUMN depositor_id BIGINT UNSIGNED NULL,
  ADD CONSTRAINT fk_incomes_depositor_id FOREIGN KEY (depositor_id) REFERENCES users (id);
