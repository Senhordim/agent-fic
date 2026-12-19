-- +goose Up
ALTER TABLE transactions ADD COLUMN import_fitid text;
ALTER TABLE transactions ADD COLUMN reconciliation_ignored_at timestamptz;
CREATE UNIQUE INDEX transactions_bank_account_import_fitid_uq
  ON transactions (bank_account_id, import_fitid)
  WHERE import_fitid IS NOT NULL;

-- +goose Down
DROP INDEX transactions_bank_account_import_fitid_uq;
ALTER TABLE transactions DROP COLUMN reconciliation_ignored_at, DROP COLUMN import_fitid;
