package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type chatHub struct {
	mu    sync.RWMutex
	rooms map[uuid.UUID]map[*wsClient]struct{}
}

func newChatHub() *chatHub {
	return &chatHub{rooms: make(map[uuid.UUID]map[*wsClient]struct{})}
}

func (h *chatHub) register(client *wsClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.rooms[client.chatID] == nil {
		h.rooms[client.chatID] = make(map[*wsClient]struct{})
	}
	h.rooms[client.chatID][client] = struct{}{}
}

func (h *chatHub) unregister(client *wsClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if room := h.rooms[client.chatID]; room != nil {
		if _, ok := room[client]; ok {
			delete(room, client)
			close(client.send)
		}
		if len(room) == 0 {
			delete(h.rooms, client.chatID)
		}
	}
}

func (h *chatHub) broadcast(chatID uuid.UUID, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for client := range h.rooms[chatID] {
		select {
		case client.send <- data:
		default:
		}
	}
}

type wsClient struct {
	hub    *chatHub
	conn   *websocket.Conn
	chatID uuid.UUID
	send   chan []byte
}

func (c *wsClient) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()
	for {
		select {
		case message, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (h *Handler) chatWS(w http.ResponseWriter, r *http.Request) {
	chatID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	ticket := r.URL.Query().Get("ticket")
	userID, err := h.tokens.Parse(ticket)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if _, err := h.chats.Get(r.Context(), userID, chatID); err != nil {
		h.writeError(w, r, err)
		return
	}
	origin := r.Header.Get("Origin")
	if origin != "" && origin != h.cfg.AppBaseURL &&
		!strings.HasPrefix(origin, "http://localhost") && !strings.HasPrefix(origin, "http://127.0.0.1") {
		http.Error(w, "forbidden origin", http.StatusForbidden)
		return
	}
	upgrader := websocket.Upgrader{
		ReadBufferSize: 1024, WriteBufferSize: 1024,
		CheckOrigin: func(request *http.Request) bool { return true },
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	client := &wsClient{hub: h.hub, conn: conn, chatID: chatID, send: make(chan []byte, 16)}
	h.hub.register(client)
	go client.writePump()
	conn.SetReadLimit(1024)
	_ = conn.SetReadDeadline(time.Now().Add(70 * time.Second))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(70 * time.Second))
	})
	go func() {
		defer h.hub.unregister(client)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()
}
