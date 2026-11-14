package handler

import (
	"testing"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestToIntroDTOChatVisibility(t *testing.T) {
	chatID := uuid.New()
	tests := []struct {
		name            string
		status          domain.IntroStatus
		viewerIsContact bool
		wantChatID      *uuid.UUID
		wantTarget      bool
	}{
		{name: "contact never gets the chat of an approved intro",
			status: domain.IntroApproved, viewerIsContact: true, wantChatID: nil, wantTarget: true},
		{name: "contact sees the target of a pending intro",
			status: domain.IntroPending, viewerIsContact: true, wantChatID: nil, wantTarget: true},
		{name: "requester gets the chat of an approved intro",
			status: domain.IntroApproved, viewerIsContact: false, wantChatID: &chatID, wantTarget: true},
		{name: "requester does not see the target before approval",
			status: domain.IntroPending, viewerIsContact: false, wantChatID: &chatID, wantTarget: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			detail := domain.IntroDetail{
				Intro:  domain.IntroRequest{ID: uuid.New(), Status: tt.status},
				ChatID: &chatID,
			}

			got := toIntroDTO(detail, tt.viewerIsContact)

			assert.Equal(t, tt.wantChatID, got.ChatID)
			assert.Equal(t, tt.wantTarget, got.Target != nil)
		})
	}
}

func TestToPointsDTO(t *testing.T) {
	dealID := uuid.New()
	now := time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name     string
		overview domain.PointsOverview
		want     pointsDTO
	}{
		{name: "empty ledger is an empty list, not null",
			overview: domain.PointsOverview{Account: domain.PointAccount{Balance: 0, UpdatedAt: now}},
			want: pointsDTO{
				Account:      pointAccountDTO{Balance: 0, UpdatedAt: now},
				Transactions: []pointTransactionDTO{},
			}},
		{name: "maps balance, reserved and signed entries",
			overview: domain.PointsOverview{
				Account: domain.PointAccount{UserID: uuid.New(), Balance: 40, Reserved: 60, UpdatedAt: now},
				Transactions: []domain.PointTransaction{
					{ID: dealID, DealID: &dealID, Kind: domain.PointReserve, Amount: -60, CreatedAt: now},
				},
			},
			want: pointsDTO{
				Account: pointAccountDTO{Balance: 40, Reserved: 60, UpdatedAt: now},
				Transactions: []pointTransactionDTO{
					{ID: dealID, DealID: &dealID, Kind: "RESERVE", Amount: -60, CreatedAt: now},
				},
			}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, toPointsDTO(tt.overview))
		})
	}
}
