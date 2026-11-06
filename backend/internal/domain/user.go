package domain

import (
	"time"

	"github.com/google/uuid"
)

// UserStatus describes whether an account may use the platform.
type UserStatus string

const (
	UserActive    UserStatus = "active"
	UserSuspended UserStatus = "suspended"
	UserDeleted   UserStatus = "deleted"
)

// SkillLevel is the self-declared proficiency for a skill.
type SkillLevel string

const (
	LevelBeginner     SkillLevel = "beginner"
	LevelIntermediate SkillLevel = "intermediate"
	LevelExpert       SkillLevel = "expert"
)

// User is the account aggregate root.
type User struct {
	ID              uuid.UUID
	Email           string
	PasswordHash    string
	DisplayName     string
	Status          UserStatus
	Locale          string
	EmailVerifiedAt *time.Time
	CreatedAt       time.Time
	DeletedAt       *time.Time
}

// Verified reports whether the account has confirmed its e-mail address.
func (u User) Verified() bool { return u.EmailVerifiedAt != nil }

// Profile is the publicly discoverable part of a user.
type Profile struct {
	UserID       uuid.UUID
	Headline     string
	Bio          string
	Timezone     string
	Availability string
	AvatarURL    string
	OpenToIntros bool
	UpdatedAt    time.Time
}

// Skill is a catalog entry with normalized aliases.
type Skill struct {
	ID            uuid.UUID
	CanonicalName string
	Aliases       []string
}

// UserSkill links a user to a catalog skill.
type UserSkill struct {
	SkillID uuid.UUID
	Name    string
	Level   SkillLevel
	Years   int
}

// UserProfile bundles account, profile and structured attributes.
type UserProfile struct {
	User      User
	Profile   Profile
	Skills    []UserSkill
	Interests []string
}

// UserSummary is the minimal identity other participants may see.
type UserSummary struct {
	ID          uuid.UUID
	DisplayName string
	Headline    string
	AvatarURL   string
}

// Session is a rotating refresh-token session. Only the token hash is stored.
type Session struct {
	ID               uuid.UUID
	UserID           uuid.UUID
	RefreshTokenHash string
	ExpiresAt        time.Time
	RevokedAt        *time.Time
	UserAgent        string
	CreatedAt        time.Time
}

// AuthTokenType distinguishes verification from password-reset tokens.
type AuthTokenType string

const (
	TokenVerifyEmail   AuthTokenType = "verify_email"
	TokenPasswordReset AuthTokenType = "password_reset"
)

// AuthToken is a single-use, hashed e-mail token.
type AuthToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Type      AuthTokenType
	TokenHash string
	ExpiresAt time.Time
	UsedAt    *time.Time
	CreatedAt time.Time
}

// ConsentType identifies a granular legal permission.
type ConsentType string

const (
	ConsentProfileProcessing      ConsentType = "profile_processing"
	ConsentNetworkProcessing      ConsentType = "network_processing"
	ConsentEmailNotifications     ConsentType = "email_notifications"
	ConsentProfileDiscoverability ConsentType = "profile_discoverability"
)

// RequiredConsentTypes are needed before an intro request may be submitted.
var RequiredConsentTypes = []ConsentType{ConsentProfileProcessing, ConsentNetworkProcessing}

// ValidConsentType reports whether the type is part of the consent catalog.
func ValidConsentType(t ConsentType) bool {
	switch t {
	case ConsentProfileProcessing, ConsentNetworkProcessing,
		ConsentEmailNotifications, ConsentProfileDiscoverability:
		return true
	}
	return false
}

// Required reports whether the consent type is mandatory for matching.
func (t ConsentType) Required() bool {
	return t == ConsentProfileProcessing || t == ConsentNetworkProcessing
}

// Consent is an append-only consent record; revocation sets revoked_at.
type Consent struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	Type          ConsentType
	PolicyVersion string
	GrantedAt     time.Time
	RevokedAt     *time.Time
	Source        string
}

// Active reports whether this consent record is currently effective.
func (c Consent) Active() bool { return c.RevokedAt == nil }

// Block records that blocker must never interact with blocked again.
type Block struct {
	BlockerID uuid.UUID
	BlockedID uuid.UUID
	CreatedAt time.Time
}
