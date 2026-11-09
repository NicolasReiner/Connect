package handler

import (
	"net/http"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
)

type decisionRequest struct {
	Reason string `json:"reason"`
}

func (h *Handler) listIntros(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	box := r.URL.Query().Get("box")
	if box != "" && box != "incoming" {
		h.writeError(w, r, domain.NewError(domain.CodeValidation))
		return
	}
	before, err := queryTime(r, "before")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	items, err := h.intros.Inbox(r.Context(), userID, r.URL.Query().Get("status"),
		queryLimit(r, 30, 100), before)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	result := make([]introInboxDTO, 0, len(items))
	cursor := ""
	for _, item := range items {
		result = append(result, toIntroInboxDTO(item))
		cursor = item.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00")
	}
	writeJSON(w, http.StatusOK, pageDTO[introInboxDTO]{Items: result, NextCursor: cursor})
}

func (h *Handler) getIntro(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	introID, err := pathUUID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	detail, isContact, err := h.intros.Get(r.Context(), userID, introID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toIntroDTO(detail, isContact))
}

func (h *Handler) approveIntro(w http.ResponseWriter, r *http.Request) {
	h.decideIntro(w, r, true)
}

func (h *Handler) declineIntro(w http.ResponseWriter, r *http.Request) {
	h.decideIntro(w, r, false)
}

func (h *Handler) decideIntro(w http.ResponseWriter, r *http.Request, approve bool) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	introID, err := pathUUID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	var body decisionRequest
	if r.ContentLength != 0 {
		if !h.decode(w, r, &body) {
			return
		}
	}
	outcome, err := h.intros.Decide(r.Context(), userID, introID, approve, body.Reason)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	response := map[string]any{
		"id": outcome.Intro.ID, "status": outcome.Intro.Status,
		"already_decided": outcome.AlreadyDecided,
	}
	if outcome.Intro.DecidedAt != nil {
		response["decided_at"] = outcome.Intro.DecidedAt
	}
	// Only the mutual contact decides, and they are not a member of the chat
	// the approval creates, so its id is not part of this response.
	writeJSON(w, http.StatusOK, response)
}
