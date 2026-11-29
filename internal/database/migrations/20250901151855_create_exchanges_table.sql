-- +goose Up
CREATE TABLE exchanges (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  payment_id BIGINT UNSIGNED NOT NULL,
  income_id BIGINT UNSIGNED NOT NULL,
  amount BIGINT UNSIGNED NOT NULL,
  created_at DATETIME NULL,
  updated_at DATETIME NULL,
  CONSTRAINT fk_exchanges_payment_id FOREIGN KEY (payment_id) REFERENCES payments (id),
  CONSTRAINT fk_exchanges_income_id FOREIGN KEY (income_id) REFERENCES incomes (id)
);

-- +goose Down
DROP TABLE exchanges;
