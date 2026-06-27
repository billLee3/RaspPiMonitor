-- +goose Up
CREATE TABLE data (
  id UUID PRIMARY KEY,
  category TEXT NOT NULL,
  value TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL
);

-- +goose Down
DROP TABLE stats;
