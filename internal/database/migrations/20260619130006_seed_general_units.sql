-- +goose Up
INSERT INTO units (user_id, name, symbol, created_at, updated_at) VALUES
  (NULL, 'US Dollar', 'DOLAR', NOW(), NOW()),
  (NULL, 'Rial', 'RIAL', NOW(), NOW()),
  (NULL, 'Euro', 'EUR', NOW(), NOW()),
  (NULL, 'Gold (gram)', 'TALA_GERAM', NOW(), NOW()),
  (NULL, 'Gold (rob)', 'TALA_ROB', NOW(), NOW()),
  (NULL, 'Rent', 'RENT', NOW(), NOW()),
  (NULL, 'Ayar', 'AYAR', NOW(), NOW());

-- +goose Down
DELETE FROM units WHERE user_id IS NULL;
