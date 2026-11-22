package domain

import (
	"time"

	"github.com/google/uuid"
)

// DealStatus is the lifecycle of a price offer inside a chat.
type DealStatus string

const (
	DealOffered    DealStatus = "OFFERED"
	DealSuperseded DealStatus = "SUPERSEDED"
	DealDeclined   DealStatus = "DECLINED"
	DealWithdrawn  DealStatus = "WITHDRAWN"
	DealAccepted   DealStatus = "ACCEPTED"
	DealCompleted  DealStatus = "COMPLETED"
	DealCancelled  DealStatus = "CANCELLED"
)

// Live reports whether the deal still blocks a new offer in its chat.
func (s DealStatus) Live() bool { return s == DealOffered || s == DealAccepted }

// Deal is a price in virtual points proposed by one chat member. Once the
// other member accepts it, the requester's points are reserved until the
// requester completes the job or the target declines it.
type Deal struct {
	ID          uuid.UUID
	ChatID      uuid.UUID
	OfferedBy   *uuid.UUID
	Amount      int
	Note        string
	Status      DealStatus
	CreatedAt   time.Time
	DecidedAt   *time.Time
	CompletedAt *time.Time
}

// OfferDecision is what the counterpart or the offerer does with an offer.
type OfferDecision string

const (
	DecisionAccept   OfferDecision = "accept"
	DecisionDecline  OfferDecision = "decline"
	DecisionWithdraw OfferDecision = "withdraw"
)

// AllowedFor reports whether actor may take this decision on the deal: the
// counterpart accepts or declines, only the offerer withdraws.
func (d OfferDecision) AllowedFor(deal Deal, actorID uuid.UUID) bool {
	isOfferer := deal.OfferedBy != nil && *deal.OfferedBy == actorID
	switch d {
	case DecisionAccept, DecisionDecline:
		return !isOfferer
	case DecisionWithdraw:
		return isOfferer
	}
	return false
}

// ResultStatus is the deal status after the decision.
func (d OfferDecision) ResultStatus() DealStatus {
	switch d {
	case DecisionAccept:
		return DealAccepted
	case DecisionDecline:
		return DealDeclined
	}
	return DealWithdrawn
}

// DealRenderer turns a deal into the chat's system message text.
type DealRenderer func(Deal) string

// DealEvent is the outcome of one deal action: the affected deal (nil when a
// chat is completed without one), the system message written to the chat
// and the chat status afterwards.
type DealEvent struct {
	ChatID     uuid.UUID
	ChatStatus ChatStatus
	Deal       *Deal
	Message    Message
}

// OfferInput creates a new offer, superseding an open one.
type OfferInput struct {
	ChatID  uuid.UUID
	ActorID uuid.UUID
	Amount  int
	Note    string
	Render  DealRenderer
	Now     time.Time
}

// DecisionInput accepts, declines or withdraws one open offer.
type DecisionInput struct {
	DealID       uuid.UUID
	ActorID      uuid.UUID
	Decision     OfferDecision
	StartBalance int
	Render       DealRenderer
	Now          time.Time
}

// CloseInput completes a chat (requester) or declines the job (target).
type CloseInput struct {
	ChatID       uuid.UUID
	ActorID      uuid.UUID
	StartBalance int
	Render       DealRenderer
	Now          time.Time
}
