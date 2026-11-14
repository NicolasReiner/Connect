package handler

import (
	"net/http"
)

func (h *Handler) listNotifications(w http.ResponseWriter, r *http.Request) {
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
	items, err := h.notifications.List(r.Context(), userID, queryLimit(r, 50, 100), before)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	result := make([]notificationDTO, 0, len(items))
	cursor := ""
	for _, item := range items {
		result = append(result, toNotificationDTO(item))
		cursor = item.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00")
	}
	unread, err := h.notifications.Unread(r.Context(), userID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": result, "next_cursor": cursor, "unread": unread,
	})
}

func (h *Handler) markNotificationRead(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	id, err := pathUUID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	if err := h.notifications.MarkRead(r.Context(), userID, id); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
