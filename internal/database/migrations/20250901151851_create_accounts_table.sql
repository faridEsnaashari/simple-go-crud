-- +goose Up
CREATE TABLE accounts (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  user_id BIGINT UNSIGNED NOT NULL,
  owned_by BIGINT UNSIGNED NOT NULL,
  ballance BIGINT UNSIGNED NOT NULL,
  bank VARCHAR(100) NOT NULL,
  priority TINYINT NOT NULL,
  created_at DATETIME NULL,
  updated_at DATETIME NULL,
  CONSTRAINT fk_accounts_user_id FOREIGN KEY (user_id) REFERENCES users (id),
  CONSTRAINT fk_accounts_owned_by FOREIGN KEY (owned_by) REFERENCES users (id)
);

-- +goose Down
DROP TABLE accounts;
