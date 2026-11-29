-- +goose Up
ALTER TABLE accounts
  ADD COLUMN bank_id BIGINT UNSIGNED NULL,
  ADD CONSTRAINT fk_accounts_bank_id FOREIGN KEY (bank_id) REFERENCES banks (id);

-- +goose Down
ALTER TABLE accounts DROP FOREIGN KEY fk_accounts_bank_id;

ALTER TABLE accounts DROP COLUMN bank_id;
