-- +goose Up
INSERT INTO units (user_id, name, symbol, created_at, updated_at)
SELECT DISTINCT a.user_id, a.unit, a.unit, NOW(), NOW()
FROM accounts a
WHERE a.unit IS NOT NULL
  AND NOT EXISTS (
    SELECT 1 FROM units u WHERE u.user_id = a.user_id AND u.symbol = a.unit
  );

UPDATE accounts a
JOIN units u ON u.user_id = a.user_id AND u.symbol = a.unit
SET a.unit_id = u.id
WHERE a.unit IS NOT NULL;

-- +goose Down
SELECT 1;
