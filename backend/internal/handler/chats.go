package handler

import (
	"net/http"
)

type sendMessageRequest struct {
	Body string `json:"body"`
}

func (h *Handler) listChats(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	chats, err := h.chats.List(r.Context(), userID, queryLimit(r, 30, 100))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	items := make([]chatListDTO, 0, len(chats))
	for _, chat := range chats {
		items = append(items, toChatListDTO(chat))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) getChat(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	chatID, err := pathUUID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	detail, err := h.chats.Get(r.Context(), userID, chatID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toChatDetailDTO(detail))
}

func (h *Handler) listMessages(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	chatID, err := pathUUID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	messages, cursor, err := h.chats.Messages(r.Context(), userID, chatID,
		r.URL.Query().Get("cursor"), queryLimit(r, 50, 100))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	items := make([]messageDTO, 0, len(messages))
	for _, message := range messages {
		items = append(items, toMessageDTO(message))
	}
	writeJSON(w, http.StatusOK, pageDTO[messageDTO]{Items: items, NextCursor: cursor})
}

func (h *Handler) sendMessage(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	chatID, err := pathUUID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	var body sendMessageRequest
	if !h.decode(w, r, &body) {
		return
	}
	message, err := h.chats.Send(r.Context(), userID, chatID, body.Body)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	dto := toMessageDTO(message)
	h.hub.broadcast(chatID, map[string]any{"type": "message.created", "message": dto})
	writeJSON(w, http.StatusCreated, dto)
}

func (h *Handler) leaveChat(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	chatID, err := pathUUID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	if err := h.chats.Leave(r.Context(), userID, chatID); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
