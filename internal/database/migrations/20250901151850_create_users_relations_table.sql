-- +goose Up
CREATE TABLE user_relations (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  user_id BIGINT UNSIGNED NOT NULL,
  related_to BIGINT UNSIGNED NOT NULL,
  created_at DATETIME NULL,
  updated_at DATETIME NULL,
  CONSTRAINT fk_user_relations_user_id FOREIGN KEY (user_id) REFERENCES users (id),
  CONSTRAINT fk_user_relations_related_to FOREIGN KEY (related_to) REFERENCES users (id)
);

-- +goose Down
DROP TABLE user_relations;
