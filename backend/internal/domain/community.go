package domain

import (
	"time"

	"github.com/google/uuid"
)

// Community is a closed network defined by an invitation code.
type Community struct {
	ID              uuid.UUID
	Name            string
	Slug            string
	InviteCodeHash  string
	InvitePolicy    string
	Status          string
	InviteRotatedAt *time.Time
	InviteRotatedBy *uuid.UUID
}

// Membership links a user to a community with a role.
type Membership struct {
	CommunityID uuid.UUID
	UserID      uuid.UUID
	Role        string
	Status      string
	JoinedAt    time.Time
}

// CommunityMembership is a community plus the caller's role.
type CommunityMembership struct {
	Community Community
	Role      string
	JoinedAt  time.Time
}

// ConnectionStatus covers the explicit, mutual connection lifecycle.
type ConnectionStatus string

const (
	ConnectionPending  ConnectionStatus = "pending"
	ConnectionAccepted ConnectionStatus = "accepted"
	ConnectionDeclined ConnectionStatus = "declined"
)

// Connection is an undirected edge stored with sorted user IDs.
type Connection struct {
	ID          uuid.UUID
	UserLowID   uuid.UUID
	UserHighID  uuid.UUID
	Status      ConnectionStatus
	RequestedBy uuid.UUID
	IsTrusted   bool
	CreatedAt   time.Time
	AcceptedAt  *time.Time
}

// ParticipantIDs returns both endpoints.
func (c Connection) ParticipantIDs() [2]uuid.UUID { return [2]uuid.UUID{c.UserLowID, c.UserHighID} }

// Involves reports whether the user is one of the two endpoints.
func (c Connection) Involves(userID uuid.UUID) bool {
	return c.UserLowID == userID || c.UserHighID == userID
}

// PeerOf returns the other endpoint.
func (c Connection) PeerOf(userID uuid.UUID) uuid.UUID {
	if c.UserLowID == userID {
		return c.UserHighID
	}
	return c.UserLowID
}

// ConnectionView enriches a connection with the peer summary.
type ConnectionView struct {
	ID          uuid.UUID
	Status      ConnectionStatus
	Peer        UserSummary
	RequestedBy uuid.UUID
	Trusted     bool
	CreatedAt   time.Time
	AcceptedAt  *time.Time
}
