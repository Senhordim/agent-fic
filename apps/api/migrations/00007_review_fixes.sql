-- +goose Up
ALTER TABLE alerts ADD COLUMN resolved_at timestamptz;
CREATE INDEX alerts_household_unresolved_idx ON alerts (household_id) WHERE resolved_at IS NULL;

-- +goose Down
DROP INDEX alerts_household_unresolved_idx;
ALTER TABLE alerts DROP COLUMN resolved_at;
