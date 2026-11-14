package handler

import (
	"net/http"

	"github.com/NicolasReiner/Connect/backend/internal/service/request"
	"github.com/google/uuid"
)

type createRequestBody struct {
	CommunityID uuid.UUID `json:"community_id"`
	Text        string    `json:"text"`
}

func (h *Handler) createRequest(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	var body createRequestBody
	if !h.decode(w, r, &body) {
		return
	}
	detail, err := h.requests.Create(r.Context(), userID, request.CreateInput{
		CommunityID: body.CommunityID, Text: body.Text,
	})
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toRequestDTO(detail))
}

func (h *Handler) listRequests(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	before, err := queryTime(r, "before")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	items, err := h.requests.List(r.Context(), userID, queryLimit(r, 30, 100), before)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	result := make([]requestListItemDTO, 0, len(items))
	cursor := ""
	for _, item := range items {
		result = append(result, toRequestListItemDTO(item))
		cursor = item.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00")
	}
	writeJSON(w, http.StatusOK, pageDTO[requestListItemDTO]{Items: result, NextCursor: cursor})
}

func (h *Handler) getRequest(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	requestID, err := pathUUID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	detail, err := h.requests.Get(r.Context(), userID, requestID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toRequestDTO(detail))
}

func (h *Handler) cancelRequest(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	requestID, err := pathUUID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	if err := h.requests.Cancel(r.Context(), userID, requestID); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) rematchRequest(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	requestID, err := pathUUID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	detail, err := h.requests.Rematch(r.Context(), userID, requestID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toRequestDTO(detail))
}

func (h *Handler) completeRequest(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	requestID, err := pathUUID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	if err := h.requests.Complete(r.Context(), userID, requestID); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
