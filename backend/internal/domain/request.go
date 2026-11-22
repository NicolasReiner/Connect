package domain

import (
	"time"

	"github.com/google/uuid"
)

// RequestStatus is the state of a warm-intro request.
type RequestStatus string

const (
	RequestSubmitted       RequestStatus = "SUBMITTED"
	RequestMatching        RequestStatus = "MATCHING"
	RequestWaitingForIntro RequestStatus = "WAITING_FOR_INTRO"
	RequestNoMatch         RequestStatus = "NO_MATCH"
	RequestIntroDeclined   RequestStatus = "INTRO_DECLINED"
	RequestExpired         RequestStatus = "EXPIRED"
	RequestChatActive      RequestStatus = "CHAT_ACTIVE"
	RequestCompleted       RequestStatus = "COMPLETED"
	RequestClosedByTarget  RequestStatus = "CLOSED_BY_TARGET"
	RequestCancelled       RequestStatus = "CANCELLED"
)

// Open reports whether the request still consumes an open-request quota slot.
func (s RequestStatus) Open() bool {
	switch s {
	case RequestSubmitted, RequestMatching, RequestWaitingForIntro, RequestChatActive:
		return true
	}
	return false
}

// Rematchable reports whether a new matching attempt is allowed.
func (s RequestStatus) Rematchable() bool {
	return s == RequestNoMatch || s == RequestIntroDeclined || s == RequestExpired
}

// Request is a one-sentence help request within one community.
type Request struct {
	ID          uuid.UUID
	RequesterID uuid.UUID
	CommunityID uuid.UUID
	Text        string
	Status      RequestStatus
	Attempts    int
	CreatedAt   time.Time
	UpdatedAt   time.Time
	ExpiresAt   *time.Time
	CompletedAt *time.Time
}

// MatchCandidate is one explainable target/contact proposal for a request.
type MatchCandidate struct {
	ID              uuid.UUID
	RequestID       uuid.UUID
	TargetID        uuid.UUID
	MutualContactID uuid.UUID
	Score           float64
	ScoreVersion    string
	Reasons         []string
	MatchedSkills   []string
	Status          string
	CreatedAt       time.Time
}

// MutualContactCandidate is a possible door opener for one target.
type MutualContactCandidate struct {
	UserID      uuid.UUID
	DisplayName string
	TrustScore  float64
	OpenIntros  int
}

// TargetProfile is the matching input for one eligible target.
type TargetProfile struct {
	UserID         uuid.UUID
	DisplayName    string
	Headline       string
	Bio            string
	CreatedAt      time.Time
	LastActivityAt time.Time
	Completeness   float64
	OpenToIntros   bool
	Skills         []UserSkill
	Interests      []string
	Contacts       []MutualContactCandidate
}

// MatchInput is the pure input of the matching algorithm.
type MatchInput struct {
	RequestID   uuid.UUID
	RequesterID uuid.UUID
	CommunityID uuid.UUID
	Text        string
	Now         time.Time
	Targets     []TargetProfile
	Catalog     []Skill
	Reasons     []string
}

// MatchResult is the single best proposal, or nil when no path exists.
type MatchResult struct {
	TargetID        uuid.UUID
	MutualContactID uuid.UUID
	Score           float64
	ScoreVersion    string
	Reasons         []string
	MatchedSkills   []string
}

// RequestDetail is the role-aware aggregate returned by the request service.
type RequestDetail struct {
	Request       Request
	Candidate     *MatchCandidate
	Intro         *IntroRequest
	Contact       *UserSummary
	Target        *UserSummary
	MatchedSkills []string
	ChatID        *uuid.UUID
	// Clarification carries the system question asked when keyword
	// identification could not map the request text onto any known skill,
	// for example vague speech input. Empty when the request could be matched.
	Clarification string
}

// RequestListItem is a compact list entry.
type RequestListItem struct {
	ID        uuid.UUID
	Text      string
	Status    RequestStatus
	CreatedAt time.Time
	ExpiresAt *time.Time
}
