package domain

import (
	"time"

	"github.com/google/uuid"
)

// PointTxKind is the reason for one ledger entry.
type PointTxKind string

const (
	// PointGrant is the one-time start balance.
	PointGrant PointTxKind = "GRANT"
	// PointReserve moves points from balance into an accepted deal.
	PointReserve PointTxKind = "RESERVE"
	// PointReleaseOut takes reserved points from the payer of a completed deal.
	PointReleaseOut PointTxKind = "RELEASE_OUT"
	// PointReleaseIn credits the payee of a completed deal.
	PointReleaseIn PointTxKind = "RELEASE_IN"
	// PointRefund returns reserved points when a deal is cancelled.
	PointRefund PointTxKind = "REFUND"
)

// PointAccount holds a user's virtual points. Balance is spendable; Reserved
// is bound in accepted deals and not yet released.
type PointAccount struct {
	UserID    uuid.UUID
	Balance   int
	Reserved  int
	UpdatedAt time.Time
}

// PointTransaction is one append-only ledger entry. Amount is signed from the
// account owner's point of view.
type PointTransaction struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	DealID    *uuid.UUID
	Kind      PointTxKind
	Amount    int
	CreatedAt time.Time
}

// PointsOverview is the caller's balance plus recent ledger entries.
type PointsOverview struct {
	Account      PointAccount
	Transactions []PointTransaction
}
