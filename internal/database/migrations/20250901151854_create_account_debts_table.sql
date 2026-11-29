-- +goose Up
CREATE TABLE account_debts (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  payment_id BIGINT UNSIGNED NOT NULL,
  from_user_id BIGINT UNSIGNED NOT NULL,
  to_user_id BIGINT UNSIGNED NOT NULL,
  amount BIGINT UNSIGNED NOT NULL,
  created_at DATETIME NULL,
  updated_at DATETIME NULL,
  CONSTRAINT fk_account_debts_payment_id FOREIGN KEY (payment_id) REFERENCES payments (id),
  CONSTRAINT fk_account_debts_from_user_id FOREIGN KEY (from_user_id) REFERENCES users (id),
  CONSTRAINT fk_account_debts_to_user_id FOREIGN KEY (to_user_id) REFERENCES users (id)
);

-- +goose Down
DROP TABLE account_debts;
