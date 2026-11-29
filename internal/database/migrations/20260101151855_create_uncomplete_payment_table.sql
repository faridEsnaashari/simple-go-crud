-- +goose Up
CREATE TABLE uncomplete_payments (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  amount BIGINT UNSIGNED NOT NULL,
  description VARCHAR(1000) NOT NULL,
  paid_at DATETIME NULL,
  source VARCHAR(255) NOT NULL,
  remain BIGINT UNSIGNED NOT NULL,
  account_id BIGINT UNSIGNED NOT NULL,
  created_at DATETIME NULL,
  updated_at DATETIME NULL,
  CONSTRAINT fk_uncomplete_payments_account_id FOREIGN KEY (account_id) REFERENCES accounts (id)
);

-- +goose Down
DROP TABLE uncomplete_payments;
