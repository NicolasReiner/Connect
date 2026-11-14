-- Virtual points: one account per user plus an append-only ledger.
-- Points are not money; they can never be bought, sold or paid out.
CREATE TABLE point_accounts (
    user_id uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    balance integer NOT NULL DEFAULT 0 CHECK (balance >= 0),
    reserved integer NOT NULL DEFAULT 0 CHECK (reserved >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- deal_id gets its foreign key once chat_deals exists.
CREATE TABLE point_transactions (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    deal_id uuid,
    kind text NOT NULL CHECK (kind IN ('GRANT', 'RESERVE', 'RELEASE_OUT', 'RELEASE_IN', 'REFUND')),
    amount integer NOT NULL CHECK (amount <> 0),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX point_transactions_user_idx ON point_transactions (user_id, created_at DESC, id);
