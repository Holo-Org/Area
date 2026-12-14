-- +goose Up
-- The label each looked-up choice had when it was chosen, by parameter identifier.
ALTER TABLE nodes ADD COLUMN labels jsonb NOT NULL DEFAULT '{}'::jsonb;

-- +goose Down
ALTER TABLE nodes DROP COLUMN labels;
