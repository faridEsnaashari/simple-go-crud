-- +goose Up
INSERT INTO banks (user_id, name, symbol, created_at, updated_at) VALUES
  (NULL, 'Nobitex', 'NOBITEX', NOW(), NOW()),
  (NULL, 'Resalat', 'RESALAT', NOW(), NOW()),
  (NULL, 'Bank Melli', 'MELY', NOW(), NOW()),
  (NULL, 'Bank Sepah', 'SEPAH', NOW(), NOW()),
  (NULL, 'Bank Pasargad', 'PASARGAD', NOW(), NOW()),
  (NULL, 'Blue Bank', 'BLUE', NOW(), NOW()),
  (NULL, 'Mofid Securities', 'MOFID', NOW(), NOW()),
  (NULL, 'Bitpin', 'BITPIN', NOW(), NOW()),
  (NULL, 'Digipay', 'DIGIPAY', NOW(), NOW()),
  (NULL, 'General', 'GENERAL', NOW(), NOW());

-- +goose Down
DELETE FROM banks WHERE user_id IS NULL;
