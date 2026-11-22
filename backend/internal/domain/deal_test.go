package domain

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestDealStatusLive(t *testing.T) {
	live := map[DealStatus]bool{
		DealOffered: true, DealAccepted: true, DealSuperseded: false, DealDeclined: false,
		DealWithdrawn: false, DealCompleted: false, DealCancelled: false,
	}
	for status, want := range live {
		assert.Equal(t, want, status.Live(), status)
	}
}

func TestOfferDecisionAllowedFor(t *testing.T) {
	offerer, other := uuid.New(), uuid.New()
	deal := Deal{OfferedBy: &offerer}
	tests := []struct {
		name     string
		decision OfferDecision
		deal     Deal
		actor    uuid.UUID
		want     bool
	}{
		{"counterpart accepts", DecisionAccept, deal, other, true},
		{"offerer cannot accept own offer", DecisionAccept, deal, offerer, false},
		{"counterpart declines", DecisionDecline, deal, other, true},
		{"offerer cannot decline own offer", DecisionDecline, deal, offerer, false},
		{"offerer withdraws", DecisionWithdraw, deal, offerer, true},
		{"counterpart cannot withdraw", DecisionWithdraw, deal, other, false},
		{"offer of a deleted account can be accepted", DecisionAccept, Deal{}, other, true},
		{"unknown decision is never allowed", OfferDecision("pay"), deal, other, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.decision.AllowedFor(tt.deal, tt.actor))
		})
	}
}

func TestOfferDecisionResultStatus(t *testing.T) {
	assert.Equal(t, DealAccepted, DecisionAccept.ResultStatus())
	assert.Equal(t, DealDeclined, DecisionDecline.ResultStatus())
	assert.Equal(t, DealWithdrawn, DecisionWithdraw.ResultStatus())
}
