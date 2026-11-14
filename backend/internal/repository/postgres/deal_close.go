package postgres

import (
	"context"
	"sort"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// CompleteChat lets the requester finish the job: an accepted deal releases
// the reserved points to the target, an open offer is withdrawn, and the chat
// and request are completed.
func (db *DB) CompleteChat(ctx context.Context, in domain.CloseInput) (domain.DealEvent, error) {
	var event domain.DealEvent
	err := db.withTx(ctx, func(tx pgx.Tx) error {
		c, err := lockClosingChat(ctx, tx, in, domain.RoleRequester)
		if err != nil {
			return err
		}
		deal, err := liveDeal(ctx, tx, c.id)
		if err != nil {
			return err
		}
		if err := settleOnComplete(ctx, tx, c, deal, in.StartBalance, in.Now); err != nil {
			return err
		}
		if err := closeChatAndRequest(ctx, tx, &c, domain.ChatCompleted, domain.RequestCompleted, in.Now); err != nil {
			return err
		}
		event, err = finishDealAction(ctx, tx, c, in.ActorID, deal, in.Render(derefDeal(deal)), in.Now)
		if err != nil {
			return err
		}
		ntype, payload := domain.NotifyChatClosed, map[string]string{"chat_id": c.id.String(), "reason": "completed"}
		if deal != nil && deal.Status == domain.DealCompleted {
			ntype, payload = domain.NotifyDealCompleted, dealPayload(*deal)
		}
		return notify(ctx, tx, *c.targetID, ntype, "chat", c.id, payload, in.Now)
	})
	return event, mapError(err)
}

// DeclineJob lets the target turn the job down: an open offer is withdrawn,
// an accepted deal is cancelled and refunded, and the chat is closed.
func (db *DB) DeclineJob(ctx context.Context, in domain.CloseInput) (domain.DealEvent, error) {
	var event domain.DealEvent
	err := db.withTx(ctx, func(tx pgx.Tx) error {
		c, err := lockClosingChat(ctx, tx, in, domain.RoleTarget)
		if err != nil {
			return err
		}
		deal, err := withdrawOrRefund(ctx, tx, c.id, c.requesterID, in.Now)
		if err != nil {
			return err
		}
		if err := closeChatAndRequest(ctx, tx, &c, domain.ChatClosed, domain.RequestClosedByTarget, in.Now); err != nil {
			return err
		}
		event, err = finishDealAction(ctx, tx, c, in.ActorID, deal, in.Render(derefDeal(deal)), in.Now)
		if err != nil {
			return err
		}
		return notify(ctx, tx, *c.requesterID, domain.NotifyChatClosed, "chat", c.id,
			map[string]string{"chat_id": c.id.String(), "reason": "job_declined"}, in.Now)
	})
	return event, mapError(err)
}

func lockClosingChat(ctx context.Context, tx pgx.Tx, in domain.CloseInput, role domain.ChatMemberRole) (dealChat, error) {
	c, err := lockDealChat(ctx, tx, in.ChatID, in.ActorID)
	if err != nil {
		return c, err
	}
	if err := c.requireActive(); err != nil {
		return c, err
	}
	if c.role != role {
		return c, domain.NewError(domain.CodeForbidden)
	}
	return c, nil
}

func derefDeal(deal *domain.Deal) domain.Deal {
	if deal == nil {
		return domain.Deal{}
	}
	return *deal
}

func settleOnComplete(ctx context.Context, tx pgx.Tx, c dealChat, deal *domain.Deal, startBalance int, now time.Time) error {
	if deal == nil {
		return nil
	}
	if deal.Status == domain.DealOffered {
		return setDealStatus(ctx, tx, deal, domain.DealWithdrawn, now)
	}
	if err := ensurePointAccount(ctx, tx, *c.targetID, startBalance, now); err != nil {
		return err
	}
	if err := releasePoints(ctx, tx, *deal, *c.requesterID, *c.targetID, now); err != nil {
		return err
	}
	return setDealStatus(ctx, tx, deal, domain.DealCompleted, now)
}

// withdrawOrRefund ends the chat's live deal without paying the target.
func withdrawOrRefund(ctx context.Context, tx pgx.Tx, chatID uuid.UUID, requesterID *uuid.UUID, now time.Time) (*domain.Deal, error) {
	deal, err := liveDeal(ctx, tx, chatID)
	if err != nil || deal == nil {
		return deal, err
	}
	if deal.Status == domain.DealOffered {
		return deal, setDealStatus(ctx, tx, deal, domain.DealWithdrawn, now)
	}
	if requesterID == nil {
		return deal, domain.NewError(domain.CodeConflict)
	}
	if err := refundPoints(ctx, tx, *deal, *requesterID, now); err != nil {
		return deal, err
	}
	return deal, setDealStatus(ctx, tx, deal, domain.DealCancelled, now)
}

// blockAcceptedDeal withdraws an open offer but refuses to strand reserved
// points: an accepted deal must be completed or declined in the chat first.
func blockAcceptedDeal(ctx context.Context, tx pgx.Tx, chatID uuid.UUID, now time.Time) error {
	deal, err := liveDeal(ctx, tx, chatID)
	if err != nil || deal == nil {
		return err
	}
	if deal.Status == domain.DealAccepted {
		return domain.NewError(domain.CodeDealInProgress)
	}
	return setDealStatus(ctx, tx, deal, domain.DealWithdrawn, now)
}

func closeChatAndRequest(ctx context.Context, tx pgx.Tx, c *dealChat, chat domain.ChatStatus, request domain.RequestStatus, now time.Time) error {
	if _, err := tx.Exec(ctx, `UPDATE chats SET status = $2, closed_at = $3 WHERE id = $1`,
		c.id, string(chat), now); err != nil {
		return err
	}
	c.status = chat
	_, err := tx.Exec(ctx, `UPDATE requests SET status = $2, updated_at = $3,
		completed_at = CASE WHEN $2 = 'COMPLETED' THEN $3 ELSE completed_at END
		WHERE id = $1 AND status = 'CHAT_ACTIVE'`, c.requestID, string(request), now)
	return err
}

// ensurePointAccount opens an account with its start balance if missing.
func ensurePointAccount(ctx context.Context, tx pgx.Tx, userID uuid.UUID, startBalance int, now time.Time) error {
	_, err := insertPointAccount(ctx, tx, userID, uuid.New(), startBalance, now)
	return err
}

// lockPointAccounts locks accounts in user-ID order so that two deals moving
// points between the same users in opposite directions cannot deadlock.
func lockPointAccounts(ctx context.Context, tx pgx.Tx, ids ...uuid.UUID) error {
	sorted := append([]uuid.UUID(nil), ids...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].String() < sorted[j].String() })
	for _, id := range sorted {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM point_accounts WHERE user_id = $1 FOR UPDATE`, id); err != nil {
			return err
		}
	}
	return nil
}

func bookPoints(ctx context.Context, tx pgx.Tx, userID, dealID uuid.UUID, kind domain.PointTxKind, amount int, now time.Time) error {
	_, err := tx.Exec(ctx, `INSERT INTO point_transactions (id, user_id, deal_id, kind, amount, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)`, uuid.New(), userID, dealID, string(kind), amount, now)
	return err
}

func reservePoints(ctx context.Context, tx pgx.Tx, deal domain.Deal, requesterID uuid.UUID, now time.Time) error {
	tag, err := tx.Exec(ctx, `UPDATE point_accounts SET balance = balance - $2,
		reserved = reserved + $2, updated_at = $3 WHERE user_id = $1 AND balance >= $2`,
		requesterID, deal.Amount, now)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.NewError(domain.CodeInsufficientPoints)
	}
	return bookPoints(ctx, tx, requesterID, deal.ID, domain.PointReserve, -deal.Amount, now)
}

func releasePoints(ctx context.Context, tx pgx.Tx, deal domain.Deal, requesterID, targetID uuid.UUID, now time.Time) error {
	if err := lockPointAccounts(ctx, tx, requesterID, targetID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE point_accounts SET reserved = reserved - $2, updated_at = $3
		WHERE user_id = $1`, requesterID, deal.Amount, now); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE point_accounts SET balance = balance + $2, updated_at = $3
		WHERE user_id = $1`, targetID, deal.Amount, now); err != nil {
		return err
	}
	if err := bookPoints(ctx, tx, requesterID, deal.ID, domain.PointReleaseOut, -deal.Amount, now); err != nil {
		return err
	}
	return bookPoints(ctx, tx, targetID, deal.ID, domain.PointReleaseIn, deal.Amount, now)
}

func refundPoints(ctx context.Context, tx pgx.Tx, deal domain.Deal, requesterID uuid.UUID, now time.Time) error {
	if _, err := tx.Exec(ctx, `UPDATE point_accounts SET balance = balance + $2,
		reserved = reserved - $2, updated_at = $3 WHERE user_id = $1`,
		requesterID, deal.Amount, now); err != nil {
		return err
	}
	return bookPoints(ctx, tx, requesterID, deal.ID, domain.PointRefund, deal.Amount, now)
}
