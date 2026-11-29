-- +goose Up
UPDATE accounts
JOIN banks ON banks.symbol = accounts.bank AND banks.user_id IS NULL
SET accounts.bank_id = banks.id
WHERE accounts.bank IS NOT NULL;

-- +goose Down
SELECT 1;
