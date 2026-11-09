package handler

import (
	"testing"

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
