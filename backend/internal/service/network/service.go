// Package network owns communities, explicit mutual connections, blocks and
// trust-and-safety reports.
package network

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

// Store is the persistence contract for network features.
type Store interface {
	ListMemberships(ctx context.Context, userID uuid.UUID) ([]domain.CommunityMembership, error)
	FindCommunityByInviteHash(ctx context.Context, hash string) (domain.Community, error)
	AddMembership(ctx context.Context, communityID, userID uuid.UUID, now time.Time) error
	IsActiveMember(ctx context.Context, communityID, userID uuid.UUID) (bool, error)
	ListConnections(ctx context.Context, userID uuid.UUID) ([]domain.ConnectionView, error)
	CreateConnection(ctx context.Context, c domain.Connection) (domain.Connection, error)
	AcceptConnection(ctx context.Context, id, actor uuid.UUID, now time.Time) (domain.Connection, error)
	DeclineConnection(ctx context.Context, id, actor uuid.UUID, now time.Time) (domain.Connection, error)
	DeleteConnection(ctx context.Context, id, actor uuid.UUID) error
	AreConnected(ctx context.Context, a, b uuid.UUID) (bool, error)
	IsBlocked(ctx context.Context, a, b uuid.UUID) (bool, error)
	FindSharedCommunities(ctx context.Context, a, b uuid.UUID) ([]uuid.UUID, error)
	GetRequestCommunity(ctx context.Context, requestID uuid.UUID) (uuid.UUID, error)
	GetMessageCommunity(ctx context.Context, messageID uuid.UUID) (uuid.UUID, error)
	IsChatMember(ctx context.Context, messageID, userID uuid.UUID) (bool, error)
	BlockUser(ctx context.Context, blockerID, blockedID uuid.UUID, now time.Time) error
	UnblockUser(ctx context.Context, blockerID, blockedID uuid.UUID) error
	CreateReport(ctx context.Context, report domain.Report, now time.Time) error
	AppendAudit(ctx context.Context, event domain.AuditEvent) error
}

// Service implements network use cases.
type Service struct {
	store Store
	now   func() time.Time
	newID func() uuid.UUID
}

// NewService wires a network service.
func NewService(store Store) *Service {
	return &Service{store: store, now: time.Now, newID: uuid.New}
}

// ListCommunities returns the caller's active memberships.
func (s *Service) ListCommunities(ctx context.Context, userID uuid.UUID) ([]domain.CommunityMembership, error) {
	return s.store.ListMemberships(ctx, userID)
}

// JoinCommunity validates an invite code and creates membership.
func (s *Service) JoinCommunity(ctx context.Context, userID uuid.UUID, inviteCode string) (domain.Community, error) {
	code := strings.TrimSpace(inviteCode)
	if len(code) < 4 || len(code) > 200 {
		return domain.Community{}, domain.NewError(domain.CodeInvalidInvite)
	}
	sum := sha256.Sum256([]byte(code))
	community, err := s.store.FindCommunityByInviteHash(ctx, hex.EncodeToString(sum[:]))
	if err != nil {
		if domain.CodeOf(err) == domain.CodeNotFound {
			return domain.Community{}, domain.NewError(domain.CodeInvalidInvite)
		}
		return domain.Community{}, err
	}
	if err := s.store.AddMembership(ctx, community.ID, userID, s.now().UTC()); err != nil {
		return domain.Community{}, err
	}
	s.audit(ctx, userID, "community.joined", "community", community.ID)
	return community, nil
}

// ListConnections returns all accepted and pending links of the caller.
func (s *Service) ListConnections(ctx context.Context, userID uuid.UUID) ([]domain.ConnectionView, error) {
	return s.store.ListConnections(ctx, userID)
}

// InviteConnection requests a mutual connection in a shared community.
func (s *Service) InviteConnection(ctx context.Context, actorID, targetID, communityID uuid.UUID) (domain.Connection, error) {
	if actorID == targetID {
		return domain.Connection{}, domain.NewError(domain.CodeSelfAction)
	}
	if ok, err := s.store.IsActiveMember(ctx, communityID, actorID); err != nil {
		return domain.Connection{}, err
	} else if !ok {
		return domain.Connection{}, domain.NewError(domain.CodeForbidden)
	}
	if ok, err := s.store.IsActiveMember(ctx, communityID, targetID); err != nil {
		return domain.Connection{}, err
	} else if !ok {
		return domain.Connection{}, domain.NewError(domain.CodeNotFound)
	}
	if blocked, err := s.store.IsBlocked(ctx, actorID, targetID); err != nil {
		return domain.Connection{}, err
	} else if blocked {
		return domain.Connection{}, domain.NewError(domain.CodeBlocked)
	}
	if connected, err := s.store.AreConnected(ctx, actorID, targetID); err != nil {
		return domain.Connection{}, err
	} else if connected {
		return domain.Connection{}, domain.NewError(domain.CodeAlreadyConnected)
	}
	low, high := actorID, targetID
	if high.String() < low.String() {
		low, high = high, low
	}
	now := s.now().UTC()
	conn, err := s.store.CreateConnection(ctx, domain.Connection{
		ID: s.newID(), UserLowID: low, UserHighID: high,
		Status: domain.ConnectionPending, RequestedBy: actorID,
		CreatedAt: now,
	})
	if err != nil {
		return domain.Connection{}, err
	}
	s.audit(ctx, actorID, "connection.invited", "connection", conn.ID)
	return conn, nil
}

// AcceptConnection confirms an invitation addressed to the caller.
func (s *Service) AcceptConnection(ctx context.Context, actorID, connectionID uuid.UUID) (domain.Connection, error) {
	conn, err := s.store.AcceptConnection(ctx, connectionID, actorID, s.now().UTC())
	if err != nil {
		return conn, err
	}
	s.audit(ctx, actorID, "connection.accepted", "connection", conn.ID)
	return conn, nil
}

// DeclineConnection rejects an invitation addressed to the caller.
func (s *Service) DeclineConnection(ctx context.Context, actorID, connectionID uuid.UUID) (domain.Connection, error) {
	return s.store.DeclineConnection(ctx, connectionID, actorID, s.now().UTC())
}

// DeleteConnection removes a connection for either participant.
func (s *Service) DeleteConnection(ctx context.Context, actorID, connectionID uuid.UUID) error {
	return s.store.DeleteConnection(ctx, connectionID, actorID)
}

// Block hides a user from matching, closes shared chats and cancels intros.
func (s *Service) Block(ctx context.Context, blockerID, blockedID uuid.UUID) error {
	if blockerID == blockedID {
		return domain.NewError(domain.CodeSelfAction)
	}
	now := s.now().UTC()
	if err := s.store.BlockUser(ctx, blockerID, blockedID, now); err != nil {
		return err
	}
	s.audit(ctx, blockerID, "user.blocked", "user", blockedID)
	return nil
}

// Unblock removes a block.
func (s *Service) Unblock(ctx context.Context, blockerID, blockedID uuid.UUID) error {
	return s.store.UnblockUser(ctx, blockerID, blockedID)
}

// Report records a trust-and-safety report without copying content. The
// community is derived from the reported object; user reports need an explicit
// community when the two users share more than one.
func (s *Service) Report(ctx context.Context, reporterID, communityID uuid.UUID, targetType string, targetID uuid.UUID, reason string) (domain.Report, error) {
	targetType = strings.ToLower(strings.TrimSpace(targetType))
	reason = strings.TrimSpace(reason)
	if targetType != "user" && targetType != "message" && targetType != "request" {
		return domain.Report{}, domain.NewError(domain.CodeValidation)
	}
	if utf8.RuneCountInString(reason) < 3 || utf8.RuneCountInString(reason) > 500 {
		return domain.Report{}, domain.NewError(domain.CodeValidation)
	}
	var err error
	switch targetType {
	case "user":
		communityID, err = s.reportCommunityForUser(ctx, reporterID, targetID, communityID)
	case "request":
		communityID, err = s.reportCommunityForRequest(ctx, reporterID, targetID, communityID)
	case "message":
		communityID, err = s.reportCommunityForMessage(ctx, reporterID, targetID, communityID)
	}
	if err != nil {
		return domain.Report{}, err
	}
	now := s.now().UTC()
	report := domain.Report{
		ID: s.newID(), ReporterID: reporterID, CommunityID: communityID,
		TargetType: targetType, TargetID: targetID, Reason: reason,
		Status: "open", CreatedAt: now,
	}
	if err := s.store.CreateReport(ctx, report, now); err != nil {
		return domain.Report{}, err
	}
	return report, nil
}

func (s *Service) reportCommunityForUser(ctx context.Context, reporterID, targetID, requested uuid.UUID) (uuid.UUID, error) {
	if requested == uuid.Nil {
		shared, err := s.store.FindSharedCommunities(ctx, reporterID, targetID)
		if err != nil {
			return uuid.Nil, err
		}
		if len(shared) != 1 {
			return uuid.Nil, domain.NewError(domain.CodeValidation)
		}
		requested = shared[0]
	}
	if ok, err := s.store.IsActiveMember(ctx, requested, reporterID); err != nil {
		return uuid.Nil, err
	} else if !ok {
		return uuid.Nil, domain.NewError(domain.CodeValidation)
	}
	if ok, err := s.store.IsActiveMember(ctx, requested, targetID); err != nil {
		return uuid.Nil, err
	} else if !ok {
		return uuid.Nil, domain.NewError(domain.CodeValidation)
	}
	return requested, nil
}

func (s *Service) reportCommunityForRequest(ctx context.Context, reporterID, requestID, requested uuid.UUID) (uuid.UUID, error) {
	communityID, err := s.store.GetRequestCommunity(ctx, requestID)
	if err != nil {
		return uuid.Nil, err
	}
	if requested != uuid.Nil && requested != communityID {
		return uuid.Nil, domain.NewError(domain.CodeValidation)
	}
	if ok, err := s.store.IsActiveMember(ctx, communityID, reporterID); err != nil {
		return uuid.Nil, err
	} else if !ok {
		return uuid.Nil, domain.NewError(domain.CodeValidation)
	}
	return communityID, nil
}

func (s *Service) reportCommunityForMessage(ctx context.Context, reporterID, messageID, requested uuid.UUID) (uuid.UUID, error) {
	communityID, err := s.store.GetMessageCommunity(ctx, messageID)
	if err != nil {
		return uuid.Nil, err
	}
	if requested != uuid.Nil && requested != communityID {
		return uuid.Nil, domain.NewError(domain.CodeValidation)
	}
	if ok, err := s.store.IsChatMember(ctx, messageID, reporterID); err != nil {
		return uuid.Nil, err
	} else if !ok {
		return uuid.Nil, domain.NewError(domain.CodeForbidden)
	}
	return communityID, nil
}

func (s *Service) audit(ctx context.Context, actorID uuid.UUID, action, entityType string, entityID uuid.UUID) {
	_ = s.store.AppendAudit(ctx, domain.AuditEvent{
		ID: s.newID(), ActorID: &actorID, Action: action, EntityType: entityType,
		EntityID: entityID, CreatedAt: s.now().UTC(), Metadata: map[string]string{},
	})
}
