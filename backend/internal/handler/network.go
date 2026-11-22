package handler

import (
	"net/http"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type joinCommunityRequest struct {
	InviteCode string `json:"invite_code"`
}

type inviteConnectionRequest struct {
	TargetID    uuid.UUID `json:"target_id"`
	CommunityID uuid.UUID `json:"community_id"`
}

type blockRequest struct {
	UserID uuid.UUID `json:"user_id"`
}

type reportRequest struct {
	CommunityID uuid.UUID `json:"community_id"`
	TargetType  string    `json:"target_type"`
	TargetID    uuid.UUID `json:"target_id"`
	Reason      string    `json:"reason"`
}

type connectionResultDTO struct {
	ID          uuid.UUID               `json:"id"`
	Status      domain.ConnectionStatus `json:"status"`
	RequestedBy uuid.UUID               `json:"requested_by"`
	CreatedAt   time.Time               `json:"created_at"`
}

func (h *Handler) listCommunities(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	memberships, err := h.network.ListCommunities(r.Context(), userID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	items := make([]communityDTO, 0, len(memberships))
	for _, membership := range memberships {
		items = append(items, toCommunityDTO(membership))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) joinCommunity(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	var body joinCommunityRequest
	if !h.decode(w, r, &body) {
		return
	}
	community, err := h.network.JoinCommunity(r.Context(), userID, body.InviteCode)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, communityDTO{
		ID: community.ID, Name: community.Name, Slug: community.Slug,
		Role: "member", JoinedAt: time.Now().UTC(),
	})
}

func (h *Handler) searchMembers(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	communityID, err := pathUUID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	members, err := h.profile.SearchMembers(r.Context(), communityID, userID, r.URL.Query().Get("q"))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	items := make([]personDTO, 0, len(members))
	for _, member := range members {
		items = append(items, toPersonDTO(member))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) listConnections(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	connections, err := h.network.ListConnections(r.Context(), userID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	items := make([]connectionDTO, 0, len(connections))
	for _, connection := range connections {
		items = append(items, toConnectionDTO(connection))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) inviteConnection(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	var body inviteConnectionRequest
	if !h.decode(w, r, &body) {
		return
	}
	connection, err := h.network.InviteConnection(r.Context(), userID, body.TargetID, body.CommunityID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, connectionResultDTO{
		ID: connection.ID, Status: connection.Status,
		RequestedBy: connection.RequestedBy, CreatedAt: connection.CreatedAt,
	})
}

func (h *Handler) acceptConnection(w http.ResponseWriter, r *http.Request) {
	h.decideConnection(w, r, true)
}

func (h *Handler) declineConnection(w http.ResponseWriter, r *http.Request) {
	h.decideConnection(w, r, false)
}

func (h *Handler) decideConnection(w http.ResponseWriter, r *http.Request, accept bool) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	connectionID, err := pathUUID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	var connection domain.Connection
	if accept {
		connection, err = h.network.AcceptConnection(r.Context(), userID, connectionID)
	} else {
		connection, err = h.network.DeclineConnection(r.Context(), userID, connectionID)
	}
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, connectionResultDTO{
		ID: connection.ID, Status: connection.Status,
		RequestedBy: connection.RequestedBy, CreatedAt: connection.CreatedAt,
	})
}

func (h *Handler) deleteConnection(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	connectionID, err := pathUUID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	if err := h.network.DeleteConnection(r.Context(), userID, connectionID); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) blockUser(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	var body blockRequest
	if !h.decode(w, r, &body) {
		return
	}
	if err := h.network.Block(r.Context(), userID, body.UserID); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) unblockUser(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	blockedID, err := uuid.Parse(chi.URLParam(r, "userId"))
	if err != nil {
		h.writeError(w, r, domain.NewError(domain.CodeValidation))
		return
	}
	if err := h.network.Unblock(r.Context(), userID, blockedID); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) createReport(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	var body reportRequest
	if !h.decode(w, r, &body) {
		return
	}
	report, err := h.network.Report(r.Context(), userID, body.CommunityID, body.TargetType, body.TargetID, body.Reason)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toReportDTO(report))
}
