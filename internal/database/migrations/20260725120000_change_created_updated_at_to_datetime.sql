-- +goose Up
ALTER TABLE accounts
  MODIFY created_at DATETIME NULL,
  MODIFY updated_at DATETIME NULL;

ALTER TABLE payments
  MODIFY created_at DATETIME NULL,
  MODIFY updated_at DATETIME NULL;

ALTER TABLE incomes
  MODIFY created_at DATETIME NULL,
  MODIFY updated_at DATETIME NULL;

ALTER TABLE account_debts
  MODIFY created_at DATETIME NULL,
  MODIFY updated_at DATETIME NULL;

ALTER TABLE exchanges
  MODIFY created_at DATETIME NULL,
  MODIFY updated_at DATETIME NULL;

ALTER TABLE users
  MODIFY created_at DATETIME NULL,
  MODIFY updated_at DATETIME NULL;

ALTER TABLE user_relations
  MODIFY created_at DATETIME NULL,
  MODIFY updated_at DATETIME NULL;

-- +goose Down
SELECT 1;
