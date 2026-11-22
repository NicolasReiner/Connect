package domain

import (
	"time"

	"github.com/google/uuid"
)

// IntroStatus is the decision state of an intro request.
type IntroStatus string

const (
	IntroPending   IntroStatus = "PENDING"
	IntroApproved  IntroStatus = "APPROVED"
	IntroDeclined  IntroStatus = "DECLINED"
	IntroExpired   IntroStatus = "EXPIRED"
	IntroCancelled IntroStatus = "CANCELLED"
)

// IntroRequest asks exactly one mutual contact to introduce requester and target.
type IntroRequest struct {
	ID              uuid.UUID
	RequestID       uuid.UUID
	CandidateID     uuid.UUID
	MutualContactID uuid.UUID
	Status          IntroStatus
	Message         string
	DeclineReason   string
	CreatedAt       time.Time
	ExpiresAt       time.Time
	DecidedAt       *time.Time
}

// Expired reports whether the decision window has passed.
func (i IntroRequest) Expired(now time.Time) bool {
	return i.Status == IntroPending && !now.Before(i.ExpiresAt)
}

// IntroDetail is the mutual contact's read model.
type IntroDetail struct {
	Intro         IntroRequest
	Request       Request
	Requester     UserSummary
	Target        UserSummary
	Contact       UserSummary
	Reasons       []string
	MatchedSkills []string
	Score         float64
	ChatID        *uuid.UUID
}

// DecideOutcome is the result of an approve/decline attempt.
type DecideOutcome struct {
	Intro          IntroRequest
	Chat           *Chat
	AlreadyDecided bool
}

// IntroInboxItem is a compact inbox entry.
type IntroInboxItem struct {
	ID            uuid.UUID
	RequesterName string
	TargetName    string
	RequestText   string
	Status        IntroStatus
	CreatedAt     time.Time
	ExpiresAt     time.Time
}

// ChatStatus is the lifecycle of a three-person chat.
type ChatStatus string

const (
	ChatActive    ChatStatus = "active"
	ChatCompleted ChatStatus = "completed"
	ChatClosed    ChatStatus = "closed"
)

// Chat is a warm-intro conversation with exactly three members initially.
type Chat struct {
	ID             uuid.UUID
	IntroRequestID uuid.UUID
	Status         ChatStatus
	CreatedAt      time.Time
	ClosedAt       *time.Time
	LastActivityAt time.Time
}

// ChatMemberRole distinguishes the participants of a chat.
type ChatMemberRole string

const (
	RoleRequester ChatMemberRole = "requester"
	RoleTarget    ChatMemberRole = "target"
	// RoleContact only appears in chats created before mutual contacts were
	// removed from intro chats; new chats have requester and target only.
	RoleContact ChatMemberRole = "contact"
)

// ChatMember is one participant of a chat.
type ChatMember struct {
	ChatID   uuid.UUID
	UserID   uuid.UUID
	Role     ChatMemberRole
	JoinedAt time.Time
	LeftAt   *time.Time
}

// MessageType distinguishes user and system messages.
type MessageType string

const (
	MessageText   MessageType = "text"
	MessageSystem MessageType = "system"
)

// Message is a chat message. A nil sender denotes a system message.
type Message struct {
	ID        uuid.UUID
	ChatID    uuid.UUID
	SenderID  *uuid.UUID
	Type      MessageType
	Body      string
	CreatedAt time.Time
}

// ChatParticipant is a member plus public summary.
type ChatParticipant struct {
	UserID      uuid.UUID
	DisplayName string
	Headline    string
	AvatarURL   string
	Role        ChatMemberRole
	LeftAt      *time.Time
}

// ChatListItem is a chat list entry for the calling member.
type ChatListItem struct {
	ID             uuid.UUID
	Status         ChatStatus
	RequestText    string
	Participants   []ChatParticipant
	LastMessage    string
	LastActivityAt time.Time
	Unread         int
}

// ChatDetail is the chat metadata returned to members.
type ChatDetail struct {
	Chat           Chat
	RequestText    string
	Participants   []ChatParticipant
	LastActivityAt time.Time
	// Deal is the chat's most recent offer or deal, if any.
	Deal *Deal
}

// NotificationType is the kind of in-app event.
type NotificationType string

const (
	NotifyIntroCreated   NotificationType = "intro_created"
	NotifyIntroApproved  NotificationType = "intro_approved"
	NotifyIntroDeclined  NotificationType = "intro_declined"
	NotifyIntroExpired   NotificationType = "intro_expired"
	NotifyChatStarted    NotificationType = "chat_started"
	NotifyChatClosed     NotificationType = "chat_closed"
	NotifyConsentRevoked NotificationType = "consent_revoked"
	NotifyDealOffered    NotificationType = "deal_offered"
	NotifyDealAccepted   NotificationType = "deal_accepted"
	NotifyDealDeclined   NotificationType = "deal_declined"
	NotifyDealCompleted  NotificationType = "deal_completed"
)

// Notification is an in-app message with a deep-link target.
type Notification struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	Type       NotificationType
	EntityType string
	EntityID   uuid.UUID
	Payload    map[string]string
	ReadAt     *time.Time
	CreatedAt  time.Time
}

// Report is a trust-and-safety report without copied content.
type Report struct {
	ID             uuid.UUID
	ReporterID     uuid.UUID
	CommunityID    uuid.UUID
	TargetType     string
	TargetID       uuid.UUID
	Reason         string
	Status         string
	CreatedAt      time.Time
	ResolvedAt     *time.Time
	ResolvedBy     *uuid.UUID
	Resolution     string
	ResolutionNote string
}

// AuditEvent is append-only and must never contain request or chat content.
type AuditEvent struct {
	ID          uuid.UUID
	ActorID     *uuid.UUID
	CommunityID *uuid.UUID
	Action      string
	EntityType  string
	EntityID    uuid.UUID
	Metadata    map[string]string
	CreatedAt   time.Time
}

// OutboxEvent is a transactional notification/email event.
type OutboxEvent struct {
	ID          uuid.UUID
	Topic       string
	Payload     map[string]string
	AvailableAt time.Time
	Attempts    int
	ProcessedAt *time.Time
}
