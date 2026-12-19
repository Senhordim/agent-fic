-- +goose Up
CREATE TABLE categories (
  id uuid PRIMARY KEY,
  household_id uuid NOT NULL REFERENCES households(id) ON DELETE CASCADE,
  name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 40),
  kind text NOT NULL CHECK (kind IN ('income','expense')),
  color text NOT NULL DEFAULT '#64748b',
  icon text NOT NULL DEFAULT 'circle',
  archived_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX categories_household_kind_name_uq ON categories (household_id, kind, lower(name));

CREATE TABLE bank_accounts (
  id uuid PRIMARY KEY,
  household_id uuid NOT NULL REFERENCES households(id) ON DELETE CASCADE,
  name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
  institution text NOT NULL DEFAULT '',
  type text NOT NULL CHECK (type IN ('checking','savings','cash','other')),
  initial_balance_cents bigint NOT NULL DEFAULT 0,
  archived_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX bank_accounts_household_name_uq ON bank_accounts (household_id, lower(name)) WHERE archived_at IS NULL;

CREATE TABLE credit_cards (
  id uuid PRIMARY KEY,
  household_id uuid NOT NULL REFERENCES households(id) ON DELETE CASCADE,
  name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
  issuer text NOT NULL DEFAULT '',
  limit_cents bigint NOT NULL CHECK (limit_cents >= 0),
  closing_day int NOT NULL CHECK (closing_day BETWEEN 1 AND 28),
  due_day int NOT NULL CHECK (due_day BETWEEN 1 AND 28),
  payment_account_id uuid REFERENCES bank_accounts(id) ON DELETE SET NULL,
  archived_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX credit_cards_household_name_uq ON credit_cards (household_id, lower(name)) WHERE archived_at IS NULL;

CREATE TABLE purchases (
  id uuid PRIMARY KEY,
  household_id uuid NOT NULL REFERENCES households(id) ON DELETE CASCADE,
  credit_card_id uuid NOT NULL REFERENCES credit_cards(id) ON DELETE CASCADE,
  description text NOT NULL CHECK (char_length(description) BETWEEN 1 AND 120),
  category_id uuid NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
  total_amount_cents bigint NOT NULL CHECK (total_amount_cents > 0),
  installments_count int NOT NULL CHECK (installments_count BETWEEN 1 AND 60),
  purchase_date date NOT NULL,
  created_by uuid REFERENCES users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX purchases_household_date_idx ON purchases (household_id, purchase_date);
CREATE INDEX purchases_card_idx ON purchases (credit_card_id);

CREATE TABLE card_payments (
  id uuid PRIMARY KEY,
  household_id uuid NOT NULL REFERENCES households(id) ON DELETE CASCADE,
  credit_card_id uuid NOT NULL REFERENCES credit_cards(id) ON DELETE CASCADE,
  closing_date date NOT NULL,
  bank_account_id uuid NOT NULL REFERENCES bank_accounts(id) ON DELETE RESTRICT,
  amount_cents bigint NOT NULL CHECK (amount_cents > 0),
  paid_on date NOT NULL,
  created_by uuid REFERENCES users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX card_payments_card_closing_idx ON card_payments (credit_card_id, closing_date);

CREATE TABLE transactions (
  id uuid PRIMARY KEY,
  household_id uuid NOT NULL REFERENCES households(id) ON DELETE CASCADE,
  kind text NOT NULL CHECK (kind IN ('income','expense')),
  amount_cents bigint NOT NULL CHECK (amount_cents > 0),
  occurred_on date NOT NULL,
  description text NOT NULL CHECK (char_length(description) BETWEEN 1 AND 120),
  category_id uuid REFERENCES categories(id) ON DELETE RESTRICT,
  bank_account_id uuid NOT NULL REFERENCES bank_accounts(id) ON DELETE RESTRICT,
  transfer_group_id uuid,
  card_payment_id uuid REFERENCES card_payments(id) ON DELETE CASCADE,
  future_income_id uuid,
  debt_id uuid,
  created_by uuid REFERENCES users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX transactions_household_date_idx ON transactions (household_id, occurred_on DESC);
CREATE INDEX transactions_account_idx ON transactions (bank_account_id);
CREATE INDEX transactions_category_idx ON transactions (category_id);
CREATE INDEX transactions_transfer_group_idx ON transactions (transfer_group_id) WHERE transfer_group_id IS NOT NULL;
CREATE INDEX transactions_debt_idx ON transactions (debt_id) WHERE debt_id IS NOT NULL;

CREATE TABLE future_incomes (
  id uuid PRIMARY KEY,
  household_id uuid NOT NULL REFERENCES households(id) ON DELETE CASCADE,
  description text NOT NULL CHECK (char_length(description) BETWEEN 1 AND 120),
  amount_cents bigint NOT NULL CHECK (amount_cents > 0),
  expected_on date NOT NULL,
  category_id uuid NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
  recurrence text NOT NULL CHECK (recurrence IN ('once','monthly')),
  status text NOT NULL DEFAULT 'expected' CHECK (status IN ('expected','received','cancelled')),
  received_transaction_id uuid REFERENCES transactions(id) ON DELETE SET NULL,
  created_by uuid REFERENCES users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX future_incomes_household_expected_idx ON future_incomes (household_id, expected_on);

CREATE TABLE debts (
  id uuid PRIMARY KEY,
  household_id uuid NOT NULL REFERENCES households(id) ON DELETE CASCADE,
  name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
  creditor text NOT NULL DEFAULT '',
  kind text NOT NULL CHECK (kind IN ('loan','financing','personal','revolving','other')),
  outstanding_balance_cents bigint NOT NULL CHECK (outstanding_balance_cents >= 0),
  interest_rate_monthly_bps int CHECK (interest_rate_monthly_bps >= 0),
  installment_amount_cents bigint CHECK (installment_amount_cents > 0),
  installments_remaining int CHECK (installments_remaining >= 0),
  due_day int CHECK (due_day BETWEEN 1 AND 28),
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','settled')),
  notes text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE debt_balance_updates (
  id uuid PRIMARY KEY,
  debt_id uuid NOT NULL REFERENCES debts(id) ON DELETE CASCADE,
  previous_balance_cents bigint NOT NULL,
  new_balance_cents bigint NOT NULL CHECK (new_balance_cents >= 0),
  note text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX debt_balance_updates_debt_idx ON debt_balance_updates (debt_id);

ALTER TABLE transactions
  ADD CONSTRAINT transactions_future_income_fk FOREIGN KEY (future_income_id) REFERENCES future_incomes(id) ON DELETE SET NULL,
  ADD CONSTRAINT transactions_debt_fk FOREIGN KEY (debt_id) REFERENCES debts(id) ON DELETE SET NULL;

CREATE TABLE idempotency_keys (
  household_id uuid NOT NULL REFERENCES households(id) ON DELETE CASCADE,
  key text NOT NULL CHECK (char_length(key) BETWEEN 1 AND 255),
  request_hash bytea NOT NULL,
  status_code int,
  response_body text,
  claimed_at timestamptz NOT NULL DEFAULT now(),
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (household_id, key)
);

INSERT INTO categories (id, household_id, name, kind, color, icon)
SELECT gen_random_uuid(), h.id, d.name, d.kind, d.color, d.icon
  FROM households h
 CROSS JOIN (VALUES
   ('Salário','income','#16a34a','wallet'),
   ('Outros ganhos','income','#22c55e','plus-circle'),
   ('Moradia','expense','#ef4444','home'),
   ('Mercado','expense','#f97316','shopping-cart'),
   ('Transporte','expense','#eab308','car'),
   ('Saúde','expense','#ec4899','heart-pulse'),
   ('Educação','expense','#3b82f6','book-open'),
   ('Lazer','expense','#8b5cf6','gamepad-2'),
   ('Assinaturas','expense','#06b6d4','repeat'),
   ('Dívidas','expense','#dc2626','landmark'),
   ('Outros','expense','#64748b','circle')
 ) AS d(name, kind, color, icon)
ON CONFLICT DO NOTHING;

-- +goose Down
DROP TABLE idempotency_keys, debt_balance_updates, debts, future_incomes, transactions,
           card_payments, purchases, credit_cards, bank_accounts, categories;
