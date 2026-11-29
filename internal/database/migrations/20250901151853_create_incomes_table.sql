-- +goose Up
CREATE TABLE incomes (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  account_id BIGINT UNSIGNED NOT NULL,
  depositor_id BIGINT UNSIGNED NOT NULL,
  amount BIGINT UNSIGNED NOT NULL,
  category VARCHAR(200) NOT NULL,
  description VARCHAR(500) NULL,
  created_at DATETIME NULL,
  updated_at DATETIME NULL,
  CONSTRAINT fk_incomes_account_id FOREIGN KEY (account_id) REFERENCES accounts (id),
  CONSTRAINT fk_incomes_depositor_id FOREIGN KEY (depositor_id) REFERENCES users (id)
);

-- +goose Down
DROP TABLE incomes;
