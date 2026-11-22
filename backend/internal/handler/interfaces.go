package handler

import (
	"context"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/NicolasReiner/Connect/backend/internal/service/auth"
	"github.com/NicolasReiner/Connect/backend/internal/service/profile"
	"github.com/NicolasReiner/Connect/backend/internal/service/request"
	"github.com/google/uuid"
)

// AuthAPI is the authentication use-case boundary.
type AuthAPI interface {
	Register(ctx context.Context, input auth.RegisterInput) (auth.AuthResult, error)
	Login(ctx context.Context, email, password, userAgent string) (auth.AuthResult, error)
	VerifyEmail(ctx context.Context, rawToken, userAgent string) (auth.AuthResult, error)
	Refresh(ctx context.Context, rawToken, userAgent string) (auth.AuthResult, error)
	Logout(ctx context.Context, rawToken string) error
	RequestPasswordReset(ctx context.Context, email string) (string, error)
	ConfirmPasswordReset(ctx context.Context, rawToken, newPassword string) error
	Me(ctx context.Context, userID uuid.UUID) (domain.User, error)
	UpdateDisplayName(ctx context.Context, userID uuid.UUID, name string) (domain.User, error)
}

// ProfileService is the profile use-case boundary.
type ProfileService interface {
	Get(ctx context.Context, userID uuid.UUID) (domain.UserProfile, error)
	Update(ctx context.Context, userID uuid.UUID, input profile.UpdateInput) (domain.UserProfile, error)
	ReplaceSkills(ctx context.Context, userID uuid.UUID, inputs []profile.SkillInput) error
	ReplaceInterests(ctx context.Context, userID uuid.UUID, labels []string) error
	SearchSkills(ctx context.Context, query string) ([]domain.Skill, error)
	SearchMembers(ctx context.Context, communityID, requesterID uuid.UUID, query string) ([]domain.UserSummary, error)
}

// ConsentService is the consent use-case boundary.
type ConsentService interface {
	List(ctx context.Context, userID uuid.UUID) ([]domain.Consent, error)
	Status(ctx context.Context, userID uuid.UUID) ([]domain.ConsentStatus, error)
	Grant(ctx context.Context, userID uuid.UUID, consentType domain.ConsentType, source string) (domain.Consent, error)
	Revoke(ctx context.Context, userID uuid.UUID, consentType domain.ConsentType) error
	PolicyVersion() string
}

// NetworkService is the network use-case boundary.
type NetworkService interface {
	ListCommunities(ctx context.Context, userID uuid.UUID) ([]domain.CommunityMembership, error)
	JoinCommunity(ctx context.Context, userID uuid.UUID, inviteCode string) (domain.Community, error)
	ListConnections(ctx context.Context, userID uuid.UUID) ([]domain.ConnectionView, error)
	InviteConnection(ctx context.Context, actorID, targetID, communityID uuid.UUID) (domain.Connection, error)
	AcceptConnection(ctx context.Context, actorID, connectionID uuid.UUID) (domain.Connection, error)
	DeclineConnection(ctx context.Context, actorID, connectionID uuid.UUID) (domain.Connection, error)
	DeleteConnection(ctx context.Context, actorID, connectionID uuid.UUID) error
	Block(ctx context.Context, blockerID, blockedID uuid.UUID) error
	Unblock(ctx context.Context, blockerID, blockedID uuid.UUID) error
	Report(ctx context.Context, reporterID, communityID uuid.UUID, targetType string, targetID uuid.UUID, reason string) (domain.Report, error)
}

// RequestService is the request use-case boundary.
type RequestService interface {
	Create(ctx context.Context, requesterID uuid.UUID, input request.CreateInput) (domain.RequestDetail, error)
	List(ctx context.Context, requesterID uuid.UUID, limit int, before *time.Time) ([]domain.RequestListItem, error)
	Get(ctx context.Context, requesterID, requestID uuid.UUID) (domain.RequestDetail, error)
	Rematch(ctx context.Context, requesterID, requestID uuid.UUID) (domain.RequestDetail, error)
	Cancel(ctx context.Context, requesterID, requestID uuid.UUID) error
	Complete(ctx context.Context, requesterID, requestID uuid.UUID) error
}

// IntroService is the intro use-case boundary.
type IntroService interface {
	Inbox(ctx context.Context, contactID uuid.UUID, status string, limit int, before *time.Time) ([]domain.IntroInboxItem, error)
	Get(ctx context.Context, actorID, introID uuid.UUID) (domain.IntroDetail, bool, error)
	Decide(ctx context.Context, actorID, introID uuid.UUID, approve bool, reason string) (domain.DecideOutcome, error)
}

// ChatService is the chat use-case boundary.
type ChatService interface {
	List(ctx context.Context, userID uuid.UUID, limit int) ([]domain.ChatListItem, error)
	Get(ctx context.Context, userID, chatID uuid.UUID) (domain.ChatDetail, error)
	Messages(ctx context.Context, userID, chatID uuid.UUID, cursor string, limit int) ([]domain.Message, string, error)
	Send(ctx context.Context, userID, chatID uuid.UUID, body string) (domain.Message, error)
	Leave(ctx context.Context, userID, chatID uuid.UUID) error
}

// NotificationService is the notification use-case boundary.
type NotificationService interface {
	List(ctx context.Context, userID uuid.UUID, limit int, before *time.Time) ([]domain.Notification, error)
	MarkRead(ctx context.Context, userID, id uuid.UUID) error
	Unread(ctx context.Context, userID uuid.UUID) (int, error)
}

// PrivacyService is the GDPR use-case boundary.
type PrivacyService interface {
	Export(ctx context.Context, userID uuid.UUID) (domain.UserExport, error)
	Delete(ctx context.Context, userID uuid.UUID) error
}

// PointsService is the virtual points use-case boundary.
type PointsService interface {
	Overview(ctx context.Context, userID uuid.UUID) (domain.PointsOverview, error)
}

// DealService is the chat deal use-case boundary.
type DealService interface {
	Offer(ctx context.Context, actorID, chatID uuid.UUID, amount int, note string) (domain.DealEvent, error)
	Decide(ctx context.Context, actorID, dealID uuid.UUID, decision domain.OfferDecision) (domain.DealEvent, error)
	Complete(ctx context.Context, actorID, chatID uuid.UUID) (domain.DealEvent, error)
	DeclineJob(ctx context.Context, actorID, chatID uuid.UUID) (domain.DealEvent, error)
}
