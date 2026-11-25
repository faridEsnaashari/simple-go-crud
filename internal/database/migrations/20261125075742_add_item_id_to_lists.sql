-- +goose Up
ALTER TABLE lists
ADD COLUMN item_id BIGINT NULL AFTER status,
ADD INDEX idx_lists_item_id (item_id),
ADD CONSTRAINT fk_lists_item_id FOREIGN KEY (item_id) REFERENCES items (id);

-- +goose Down
ALTER TABLE lists
DROP FOREIGN KEY fk_lists_item_id;

ALTER TABLE lists
DROP INDEX idx_lists_item_id,
DROP COLUMN item_id;
