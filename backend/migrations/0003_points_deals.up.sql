-- Virtual points: one account per user plus an append-only ledger, and the
-- price offers ("deals") agreed on inside an intro chat.
-- Points are not money; they can never be bought, sold or paid out.
CREATE TABLE point_accounts (
    user_id uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    balance integer NOT NULL DEFAULT 0 CHECK (balance >= 0),
    reserved integer NOT NULL DEFAULT 0 CHECK (reserved >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE chat_deals (
    id uuid PRIMARY KEY,
    chat_id uuid NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
    offered_by uuid REFERENCES users(id) ON DELETE SET NULL,
    amount integer NOT NULL CHECK (amount > 0),
    note text,
    status text NOT NULL CHECK (status IN
        ('OFFERED', 'SUPERSEDED', 'DECLINED', 'WITHDRAWN', 'ACCEPTED', 'COMPLETED', 'CANCELLED')),
    created_at timestamptz NOT NULL DEFAULT now(),
    decided_at timestamptz,
    completed_at timestamptz
);
CREATE INDEX chat_deals_chat_idx ON chat_deals (chat_id, created_at DESC);
-- At most one open offer or accepted deal per chat.
CREATE UNIQUE INDEX chat_deals_one_live_idx ON chat_deals (chat_id)
    WHERE status IN ('OFFERED', 'ACCEPTED');

-- Amounts are signed: RESERVE moves points from balance to reserved (-x on
-- balance), RELEASE_OUT removes them from reserved (-x), RELEASE_IN and
-- REFUND add to balance (+x; REFUND also takes x from reserved).
CREATE TABLE point_transactions (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    deal_id uuid REFERENCES chat_deals(id) ON DELETE SET NULL,
    kind text NOT NULL CHECK (kind IN ('GRANT', 'RESERVE', 'RELEASE_OUT', 'RELEASE_IN', 'REFUND')),
    amount integer NOT NULL CHECK (amount <> 0),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX point_transactions_user_idx ON point_transactions (user_id, created_at DESC, id);
