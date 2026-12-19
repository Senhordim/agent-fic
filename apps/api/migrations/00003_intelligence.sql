-- +goose Up
CREATE TABLE health_score_snapshots (
  household_id uuid NOT NULL REFERENCES households(id) ON DELETE CASCADE,
  period text NOT NULL,
  score int NOT NULL CHECK (score BETWEEN 0 AND 100),
  band text NOT NULL CHECK (band IN ('saudavel','atencao','critico')),
  computed_at timestamptz NOT NULL,
  PRIMARY KEY (household_id, period)
);

CREATE TABLE alerts (
  id uuid PRIMARY KEY,
  household_id uuid NOT NULL REFERENCES households(id) ON DELETE CASCADE,
  type text NOT NULL,
  severity text NOT NULL CHECK (severity IN ('info','warning','critical')),
  title text NOT NULL,
  body text NOT NULL,
  data jsonb NOT NULL DEFAULT '{}'::jsonb,
  dedupe_key text NOT NULL,
  period text NOT NULL,
  read_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (household_id, dedupe_key, period)
);
CREATE INDEX alerts_household_read_idx ON alerts (household_id, read_at);
CREATE INDEX alerts_household_created_idx ON alerts (household_id, created_at DESC);

-- +goose Down
DROP TABLE alerts, health_score_snapshots;
