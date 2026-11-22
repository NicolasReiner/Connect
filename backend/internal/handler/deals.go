package handler

import (
	"net/http"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

type offerRequest struct {
	Amount int    `json:"amount"`
	Note   string `json:"note"`
}

type dealDTO struct {
	ID          uuid.UUID         `json:"id"`
	ChatID      uuid.UUID         `json:"chat_id"`
	OfferedBy   *uuid.UUID        `json:"offered_by"`
	Amount      int               `json:"amount"`
	Note        string            `json:"note"`
	Status      domain.DealStatus `json:"status"`
	CreatedAt   time.Time         `json:"created_at"`
	DecidedAt   *time.Time        `json:"decided_at,omitempty"`
	CompletedAt *time.Time        `json:"completed_at,omitempty"`
}

type dealEventDTO struct {
	ChatID     uuid.UUID         `json:"chat_id"`
	ChatStatus domain.ChatStatus `json:"chat_status"`
	Deal       *dealDTO          `json:"deal"`
	Message    messageDTO        `json:"message"`
}

func toDealDTO(deal *domain.Deal) *dealDTO {
	if deal == nil {
		return nil
	}
	return &dealDTO{
		ID: deal.ID, ChatID: deal.ChatID, OfferedBy: deal.OfferedBy, Amount: deal.Amount,
		Note: deal.Note, Status: deal.Status, CreatedAt: deal.CreatedAt,
		DecidedAt: deal.DecidedAt, CompletedAt: deal.CompletedAt,
	}
}

func toDealEventDTO(event domain.DealEvent) dealEventDTO {
	return dealEventDTO{
		ChatID: event.ChatID, ChatStatus: event.ChatStatus,
		Deal: toDealDTO(event.Deal), Message: toMessageDTO(event.Message),
	}
}

// respondDeal broadcasts the system message and the new deal state to the
// chat's live clients and returns the event to the caller.
func (h *Handler) respondDeal(w http.ResponseWriter, r *http.Request, event domain.DealEvent, err error) {
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	dto := toDealEventDTO(event)
	h.hub.broadcast(event.ChatID, map[string]any{"type": "message.created", "message": dto.Message})
	h.hub.broadcast(event.ChatID, map[string]any{
		"type": "deal.updated", "deal": dto.Deal, "chat_status": dto.ChatStatus,
	})
	writeJSON(w, http.StatusOK, dto)
}

// actorAndPath resolves the caller and the {id} path parameter.
func (h *Handler) actorAndPath(w http.ResponseWriter, r *http.Request) (uuid.UUID, uuid.UUID, bool) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return uuid.Nil, uuid.Nil, false
	}
	id, err := pathUUID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return uuid.Nil, uuid.Nil, false
	}
	return userID, id, true
}

func (h *Handler) createOffer(w http.ResponseWriter, r *http.Request) {
	userID, chatID, ok := h.actorAndPath(w, r)
	if !ok {
		return
	}
	var body offerRequest
	if !h.decode(w, r, &body) {
		return
	}
	event, err := h.deals.Offer(r.Context(), userID, chatID, body.Amount, body.Note)
	h.respondDeal(w, r, event, err)
}

func (h *Handler) decideOffer(decision domain.OfferDecision) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, dealID, ok := h.actorAndPath(w, r)
		if !ok {
			return
		}
		event, err := h.deals.Decide(r.Context(), userID, dealID, decision)
		h.respondDeal(w, r, event, err)
	}
}

func (h *Handler) completeChat(w http.ResponseWriter, r *http.Request) {
	userID, chatID, ok := h.actorAndPath(w, r)
	if !ok {
		return
	}
	event, err := h.deals.Complete(r.Context(), userID, chatID)
	h.respondDeal(w, r, event, err)
}

func (h *Handler) declineJob(w http.ResponseWriter, r *http.Request) {
	userID, chatID, ok := h.actorAndPath(w, r)
	if !ok {
		return
	}
	event, err := h.deals.DeclineJob(r.Context(), userID, chatID)
	h.respondDeal(w, r, event, err)
}
