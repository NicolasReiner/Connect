package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// settleDealOnLeave keeps leaving consistent with the deal rules: the target
// leaving declines the job (refund), the requester may only leave while no
// deal is accepted.
func settleDealOnLeave(ctx context.Context, tx pgx.Tx, chatID uuid.UUID, role domain.ChatMemberRole, now time.Time) error {
	if role != domain.RoleTarget {
		return blockAcceptedDeal(ctx, tx, chatID, now)
	}
	var requesterID *uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT user_id FROM chat_members
		WHERE chat_id = $1 AND role = 'requester'`, chatID).Scan(&requesterID); err != nil &&
		!errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	_, err := withdrawOrRefund(ctx, tx, chatID, requesterID, now)
	return err
}

// blockAcceptedDealsOfRequest applies blockAcceptedDeal to the request's
// active chat before the request is cancelled or completed outside the chat.
func blockAcceptedDealsOfRequest(ctx context.Context, tx pgx.Tx, requestID uuid.UUID, now time.Time) error {
	var chatID uuid.UUID
	err := tx.QueryRow(ctx, `SELECT c.id FROM chats c
		JOIN intro_requests ir ON ir.id = c.intro_request_id
		WHERE ir.request_id = $1 AND c.status = 'active' FOR UPDATE OF c`, requestID).Scan(&chatID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return blockAcceptedDeal(ctx, tx, chatID, now)
}

// settleDealsOfUser ends every live deal in the user's active chats before
// the account is anonymized, refunding reserved points to the requester.
func settleDealsOfUser(ctx context.Context, tx pgx.Tx, userID uuid.UUID, now time.Time) error {
	rows, err := tx.Query(ctx, `SELECT c.id,
		(SELECT user_id FROM chat_members WHERE chat_id = c.id AND role = 'requester')
		FROM chats c JOIN chat_members cm ON cm.chat_id = c.id
		WHERE cm.user_id = $1 AND c.status = 'active' FOR UPDATE OF c`, userID)
	if err != nil {
		return err
	}
	type chatRef struct {
		id          uuid.UUID
		requesterID *uuid.UUID
	}
	refs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (chatRef, error) {
		var ref chatRef
		return ref, row.Scan(&ref.id, &ref.requesterID)
	})
	if err != nil {
		return err
	}
	for _, ref := range refs {
		if _, err := withdrawOrRefund(ctx, tx, ref.id, ref.requesterID, now); err != nil {
			return err
		}
	}
	return nil
}

// latestDeal returns the chat's newest offer or deal, if any.
func (db *DB) latestDeal(ctx context.Context, chatID uuid.UUID) (*domain.Deal, error) {
	deal, err := scanDeal(db.pool.QueryRow(ctx, `SELECT `+dealColumns+` FROM chat_deals
		WHERE chat_id = $1 ORDER BY created_at DESC, id DESC LIMIT 1`, chatID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, mapError(err)
	}
	return &deal, nil
}
