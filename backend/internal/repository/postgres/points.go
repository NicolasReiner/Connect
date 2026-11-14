package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// OpenPointAccount creates the account and books the start balance in one
// transaction. Concurrent first calls are safe: ON CONFLICT lets exactly one
// of them create the account and book the grant.
func (db *DB) OpenPointAccount(ctx context.Context, userID, grantID uuid.UUID, startBalance int, now time.Time) (domain.PointAccount, bool, error) {
	var account domain.PointAccount
	var created bool
	err := db.withTx(ctx, func(tx pgx.Tx) error {
		var err error
		created, err = insertPointAccount(ctx, tx, userID, grantID, startBalance, now)
		if err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT user_id, balance, reserved, updated_at
			FROM point_accounts WHERE user_id = $1`, userID).
			Scan(&account.UserID, &account.Balance, &account.Reserved, &account.UpdatedAt)
	})
	return account, created, mapError(err)
}

func insertPointAccount(ctx context.Context, tx pgx.Tx, userID, grantID uuid.UUID, startBalance int, now time.Time) (bool, error) {
	var inserted uuid.UUID
	err := tx.QueryRow(ctx, `INSERT INTO point_accounts (user_id, balance, reserved, created_at, updated_at)
		VALUES ($1, $2, 0, $3, $3) ON CONFLICT (user_id) DO NOTHING RETURNING user_id`,
		userID, startBalance, now).Scan(&inserted)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if startBalance == 0 {
		return true, nil
	}
	_, err = tx.Exec(ctx, `INSERT INTO point_transactions (id, user_id, kind, amount, created_at)
		VALUES ($1, $2, $3, $4, $5)`, grantID, userID, string(domain.PointGrant), startBalance, now)
	return true, err
}

// ListPointTransactions returns the newest ledger entries of one user.
func (db *DB) ListPointTransactions(ctx context.Context, userID uuid.UUID, limit int) ([]domain.PointTransaction, error) {
	rows, err := db.pool.Query(ctx, `SELECT id, user_id, deal_id, kind, amount, created_at
		FROM point_transactions WHERE user_id = $1
		ORDER BY created_at DESC, id DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, mapError(err)
	}
	txs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.PointTransaction, error) {
		var t domain.PointTransaction
		err := row.Scan(&t.ID, &t.UserID, &t.DealID, &t.Kind, &t.Amount, &t.CreatedAt)
		return t, err
	})
	return txs, mapError(err)
}
