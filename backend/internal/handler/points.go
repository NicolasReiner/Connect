package handler

import (
	"net/http"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

type pointAccountDTO struct {
	Balance   int       `json:"balance"`
	Reserved  int       `json:"reserved"`
	UpdatedAt time.Time `json:"updated_at"`
}

type pointTransactionDTO struct {
	ID        uuid.UUID  `json:"id"`
	DealID    *uuid.UUID `json:"deal_id"`
	Kind      string     `json:"kind"`
	Amount    int        `json:"amount"`
	CreatedAt time.Time  `json:"created_at"`
}

type pointsDTO struct {
	Account      pointAccountDTO       `json:"account"`
	Transactions []pointTransactionDTO `json:"transactions"`
}

func toPointsDTO(o domain.PointsOverview) pointsDTO {
	txs := make([]pointTransactionDTO, 0, len(o.Transactions))
	for _, t := range o.Transactions {
		txs = append(txs, pointTransactionDTO{
			ID: t.ID, DealID: t.DealID, Kind: string(t.Kind), Amount: t.Amount, CreatedAt: t.CreatedAt,
		})
	}
	return pointsDTO{
		Account: pointAccountDTO{
			Balance: o.Account.Balance, Reserved: o.Account.Reserved, UpdatedAt: o.Account.UpdatedAt,
		},
		Transactions: txs,
	}
}

func (h *Handler) getPoints(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	overview, err := h.points.Overview(r.Context(), userID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toPointsDTO(overview))
}
