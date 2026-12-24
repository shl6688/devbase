-- +goose NO TRANSACTION
-- +goose Up
INSERT INTO mig_test_items (id, tag) VALUES (1, 'seed');
