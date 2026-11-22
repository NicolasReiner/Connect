// Package points owns the virtual points accounts and their ledger. Points
// are not money: they are granted once and only move between users in deals.
package points

import (
	"context"
	"strconv"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

// Store is the persistence contract for points accounts.
type Store interface {
	// OpenPointAccount creates the account with its start balance exactly
	// once and reports whether this call created it.
	OpenPointAccount(ctx context.Context, userID, grantID uuid.UUID, startBalance int, now time.Time) (domain.PointAccount, bool, error)
	ListPointTransactions(ctx context.Context, userID uuid.UUID, limit int) ([]domain.PointTransaction, error)
	AppendAudit(ctx context.Context, event domain.AuditEvent) error
}

// Settings are the points-relevant config values.
type Settings struct {
	StartBalance int
	HistoryLimit int
}

// Service implements points use cases.
type Service struct {
	store    Store
	settings Settings
	now      func() time.Time
	newID    func() uuid.UUID
}

// NewService wires a points service.
func NewService(store Store, settings Settings) *Service {
	return &Service{store: store, settings: settings, now: time.Now, newID: uuid.New}
}

// Overview returns the caller's balance and recent ledger entries. The
// account is opened lazily, so existing users get their start balance on
// first use without a backfill.
func (s *Service) Overview(ctx context.Context, userID uuid.UUID) (domain.PointsOverview, error) {
	now := s.now().UTC()
	account, created, err := s.store.OpenPointAccount(ctx, userID, s.newID(), s.settings.StartBalance, now)
	if err != nil {
		return domain.PointsOverview{}, err
	}
	if created {
		s.auditGrant(ctx, userID, now)
	}
	txs, err := s.store.ListPointTransactions(ctx, userID, s.settings.HistoryLimit)
	if err != nil {
		return domain.PointsOverview{}, err
	}
	return domain.PointsOverview{Account: account, Transactions: txs}, nil
}

// auditGrant is best effort: a failed audit write must not hide the balance.
func (s *Service) auditGrant(ctx context.Context, userID uuid.UUID, now time.Time) {
	actor := userID
	_ = s.store.AppendAudit(ctx, domain.AuditEvent{
		ID: s.newID(), ActorID: &actor, Action: "points.account_opened",
		EntityType: "point_account", EntityID: userID,
		Metadata:  map[string]string{"start_balance": strconv.Itoa(s.settings.StartBalance)},
		CreatedAt: now,
	})
}
