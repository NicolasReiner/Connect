package postgres

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const dealColumns = `id, chat_id, offered_by, amount, COALESCE(note, ''), status,
	created_at, decided_at, completed_at`

// dealChat is a locked chat together with the caller's role in it.
type dealChat struct {
	id          uuid.UUID
	status      domain.ChatStatus
	requestID   uuid.UUID
	role        domain.ChatMemberRole
	requesterID *uuid.UUID
	targetID    *uuid.UUID
}

// counterpart returns the other party of the actor, if still present.
func (c dealChat) counterpart(actorID uuid.UUID) *uuid.UUID {
	if c.requesterID != nil && *c.requesterID == actorID {
		return c.targetID
	}
	return c.requesterID
}

// requireActive fails unless the caller is a member of an active chat with
// both parties still present.
func (c dealChat) requireActive() error {
	if c.role == "" {
		return domain.NewError(domain.CodeForbidden)
	}
	if c.status != domain.ChatActive || c.requesterID == nil || c.targetID == nil {
		return domain.NewError(domain.CodeChatClosed)
	}
	return nil
}

// lockDealChat locks the chat row so that all deal actions of one chat are
// serialized, and resolves the caller's role.
func lockDealChat(ctx context.Context, tx pgx.Tx, chatID, userID uuid.UUID) (dealChat, error) {
	c := dealChat{id: chatID}
	var role *string
	err := tx.QueryRow(ctx, `SELECT c.status, ir.request_id,
		(SELECT role FROM chat_members WHERE chat_id = c.id AND user_id = $2 AND left_at IS NULL),
		(SELECT user_id FROM chat_members WHERE chat_id = c.id AND role = 'requester'),
		(SELECT user_id FROM chat_members WHERE chat_id = c.id AND role = 'target')
		FROM chats c JOIN intro_requests ir ON ir.id = c.intro_request_id
		WHERE c.id = $1 FOR UPDATE OF c`, chatID, userID).
		Scan(&c.status, &c.requestID, &role, &c.requesterID, &c.targetID)
	if err != nil {
		return c, mapError(err)
	}
	if role != nil {
		c.role = domain.ChatMemberRole(*role)
	}
	return c, nil
}

func scanDeal(row pgx.Row) (domain.Deal, error) {
	var d domain.Deal
	err := row.Scan(&d.ID, &d.ChatID, &d.OfferedBy, &d.Amount, &d.Note, &d.Status,
		&d.CreatedAt, &d.DecidedAt, &d.CompletedAt)
	return d, err
}

// liveDeal returns the chat's open offer or accepted deal, if any.
func liveDeal(ctx context.Context, tx pgx.Tx, chatID uuid.UUID) (*domain.Deal, error) {
	deal, err := scanDeal(tx.QueryRow(ctx, `SELECT `+dealColumns+` FROM chat_deals
		WHERE chat_id = $1 AND status IN ('OFFERED', 'ACCEPTED') FOR UPDATE`, chatID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &deal, nil
}

func setDealStatus(ctx context.Context, tx pgx.Tx, deal *domain.Deal, status domain.DealStatus, now time.Time) error {
	_, err := tx.Exec(ctx, `UPDATE chat_deals SET status = $2,
		decided_at = COALESCE(decided_at, $3),
		completed_at = CASE WHEN $2 = 'COMPLETED' THEN $3 ELSE completed_at END
		WHERE id = $1`, deal.ID, string(status), now)
	if err != nil {
		return err
	}
	deal.Status = status
	if deal.DecidedAt == nil {
		deal.DecidedAt = &now
	}
	if status == domain.DealCompleted {
		deal.CompletedAt = &now
	}
	return nil
}

// insertSystemMessage writes a sender-less message and bumps chat activity.
func insertSystemMessage(ctx context.Context, tx pgx.Tx, chatID uuid.UUID, body string, now time.Time) (domain.Message, error) {
	m := domain.Message{ID: uuid.New(), ChatID: chatID, Type: domain.MessageSystem, Body: body, CreatedAt: now}
	if _, err := tx.Exec(ctx, `INSERT INTO messages (id, chat_id, sender_id, type, body, created_at)
		VALUES ($1, $2, NULL, 'system', $3, $4)`, m.ID, chatID, body, now); err != nil {
		return m, err
	}
	_, err := tx.Exec(ctx, `UPDATE chats SET last_activity_at = $2 WHERE id = $1`, chatID, now)
	return m, err
}

func dealMetadata(deal domain.Deal) map[string]string {
	return map[string]string{
		"chat_id": deal.ChatID.String(), "deal_id": deal.ID.String(),
		"amount": strconv.Itoa(deal.Amount), "status": string(deal.Status),
	}
}

// CreateOffer stores a new price offer. An open offer is superseded; an
// accepted deal blocks new offers until it is completed or cancelled.
func (db *DB) CreateOffer(ctx context.Context, in domain.OfferInput) (domain.DealEvent, error) {
	var event domain.DealEvent
	err := db.withTx(ctx, func(tx pgx.Tx) error {
		c, err := lockDealChat(ctx, tx, in.ChatID, in.ActorID)
		if err != nil {
			return err
		}
		if err := c.requireActive(); err != nil {
			return err
		}
		if err := supersedeOpenOffer(ctx, tx, in.ChatID, in.Now); err != nil {
			return err
		}
		deal, err := insertOffer(ctx, tx, in)
		if err != nil {
			return err
		}
		event, err = finishDealAction(ctx, tx, c, in.ActorID, &deal, in.Render(deal), in.Now)
		if err != nil {
			return err
		}
		return notify(ctx, tx, *c.counterpart(in.ActorID), domain.NotifyDealOffered, "chat",
			c.id, dealPayload(deal), in.Now)
	})
	return event, mapError(err)
}

func supersedeOpenOffer(ctx context.Context, tx pgx.Tx, chatID uuid.UUID, now time.Time) error {
	live, err := liveDeal(ctx, tx, chatID)
	if err != nil || live == nil {
		return err
	}
	if live.Status == domain.DealAccepted {
		return domain.NewError(domain.CodeDealInProgress)
	}
	return setDealStatus(ctx, tx, live, domain.DealSuperseded, now)
}

func insertOffer(ctx context.Context, tx pgx.Tx, in domain.OfferInput) (domain.Deal, error) {
	actor := in.ActorID
	deal := domain.Deal{
		ID: uuid.New(), ChatID: in.ChatID, OfferedBy: &actor, Amount: in.Amount,
		Note: in.Note, Status: domain.DealOffered, CreatedAt: in.Now,
	}
	_, err := tx.Exec(ctx, `INSERT INTO chat_deals (id, chat_id, offered_by, amount, note, status, created_at)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), 'OFFERED', $6)`,
		deal.ID, deal.ChatID, actor, deal.Amount, deal.Note, in.Now)
	return deal, err
}

func dealPayload(deal domain.Deal) map[string]string {
	return map[string]string{
		"chat_id": deal.ChatID.String(), "deal_id": deal.ID.String(), "amount": strconv.Itoa(deal.Amount),
	}
}

// finishDealAction writes the system message and the content-free audit
// event shared by every deal action.
func finishDealAction(ctx context.Context, tx pgx.Tx, c dealChat, actorID uuid.UUID, deal *domain.Deal, body string, now time.Time) (domain.DealEvent, error) {
	message, err := insertSystemMessage(ctx, tx, c.id, body, now)
	if err != nil {
		return domain.DealEvent{}, err
	}
	action, metadata := "chat.closed", map[string]string{"chat_id": c.id.String()}
	if deal != nil {
		action, metadata = "deal."+strings.ToLower(string(deal.Status)), dealMetadata(*deal)
	}
	if err := appendAudit(ctx, tx, actorID, action, "chat", c.id, metadata, now); err != nil {
		return domain.DealEvent{}, err
	}
	return domain.DealEvent{ChatID: c.id, ChatStatus: c.status, Deal: deal, Message: message}, nil
}

// DecideOffer accepts, declines or withdraws an open offer. Accepting
// reserves the requester's points in the same transaction.
func (db *DB) DecideOffer(ctx context.Context, in domain.DecisionInput) (domain.DealEvent, error) {
	var event domain.DealEvent
	err := db.withTx(ctx, func(tx pgx.Tx) error {
		c, deal, err := lockOffer(ctx, tx, in.DealID, in.ActorID)
		if err != nil {
			return err
		}
		if !in.Decision.AllowedFor(deal, in.ActorID) {
			return domain.NewError(domain.CodeForbidden)
		}
		if in.Decision == domain.DecisionAccept {
			if err := ensurePointAccount(ctx, tx, *c.requesterID, in.StartBalance, in.Now); err != nil {
				return err
			}
			if err := reservePoints(ctx, tx, deal, *c.requesterID, in.Now); err != nil {
				return err
			}
		}
		if err := setDealStatus(ctx, tx, &deal, in.Decision.ResultStatus(), in.Now); err != nil {
			return err
		}
		event, err = finishDealAction(ctx, tx, c, in.ActorID, &deal, in.Render(deal), in.Now)
		if err != nil {
			return err
		}
		return notifyDecision(ctx, tx, c, in.ActorID, deal, in.Now)
	})
	return event, mapError(err)
}

// lockOffer locks the chat first and then the offer, in the same order as
// every other deal action, and checks that the offer is still open.
func lockOffer(ctx context.Context, tx pgx.Tx, dealID, actorID uuid.UUID) (dealChat, domain.Deal, error) {
	var chatID uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT chat_id FROM chat_deals WHERE id = $1`, dealID).Scan(&chatID); err != nil {
		return dealChat{}, domain.Deal{}, mapError(err)
	}
	c, err := lockDealChat(ctx, tx, chatID, actorID)
	if err != nil {
		return c, domain.Deal{}, err
	}
	if err := c.requireActive(); err != nil {
		return c, domain.Deal{}, err
	}
	deal, err := scanDeal(tx.QueryRow(ctx, `SELECT `+dealColumns+` FROM chat_deals
		WHERE id = $1 FOR UPDATE`, dealID))
	if err != nil {
		return c, deal, err
	}
	if deal.Status != domain.DealOffered {
		return c, deal, domain.NewError(domain.CodeOfferNotOpen)
	}
	return c, deal, nil
}

func notifyDecision(ctx context.Context, tx pgx.Tx, c dealChat, actorID uuid.UUID, deal domain.Deal, now time.Time) error {
	types := map[domain.DealStatus]domain.NotificationType{
		domain.DealAccepted: domain.NotifyDealAccepted,
		domain.DealDeclined: domain.NotifyDealDeclined,
	}
	ntype, ok := types[deal.Status]
	if !ok {
		return nil
	}
	return notify(ctx, tx, *c.counterpart(actorID), ntype, "chat", c.id, dealPayload(deal), now)
}
