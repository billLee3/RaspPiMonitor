-- +goose Up
CREATE TABLE tests (
  id SERIAL PRIMARY KEY,
  value TEXT NOT NULL
);

-- +goose Down
DROP TABLE tests;

