-- +goose Up
CREATE TABLE category_rules (
  id uuid PRIMARY KEY,
  household_id uuid NOT NULL REFERENCES households(id) ON DELETE CASCADE,
  kind text NOT NULL CHECK (kind IN ('income','expense')),
  match_key text NOT NULL CHECK (char_length(match_key) BETWEEN 1 AND 120),
  category_id uuid NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (household_id, kind, match_key)
);
CREATE INDEX category_rules_household_idx ON category_rules (household_id);

-- +goose Down
DROP TABLE category_rules;
