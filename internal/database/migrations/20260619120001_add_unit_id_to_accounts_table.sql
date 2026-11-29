-- +goose Up
ALTER TABLE accounts
  ADD COLUMN unit_id BIGINT UNSIGNED NULL,
  ADD CONSTRAINT fk_accounts_unit_id FOREIGN KEY (unit_id) REFERENCES units (id);

-- +goose Down
ALTER TABLE accounts DROP FOREIGN KEY fk_accounts_unit_id;

ALTER TABLE accounts DROP COLUMN unit_id;
