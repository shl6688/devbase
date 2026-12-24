-- +goose Up
CREATE TABLE IF NOT EXISTS mig_test_items (
    id INTEGER NOT NULL PRIMARY KEY,
    tag TEXT NOT NULL
);