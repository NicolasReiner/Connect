package domain

import (
	"time"

	"github.com/google/uuid"
)

// AccountExport is the safe account projection for a data export.
type AccountExport struct {
	ID              uuid.UUID  `json:"id"`
	Email           string     `json:"email"`
	DisplayName     string     `json:"display_name"`
	Status          UserStatus `json:"status"`
	Locale          string     `json:"locale"`
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

// UserExport is the complete GDPR export payload for one user.
type UserExport struct {
	ExportedAt    time.Time             `json:"exported_at"`
	Account       AccountExport         `json:"account"`
	Profile       Profile               `json:"profile"`
	Skills        []UserSkill           `json:"skills"`
	Interests     []string              `json:"interests"`
	Consents      []Consent             `json:"consents"`
	Communities   []CommunityMembership `json:"communities"`
	Connections   []ConnectionView      `json:"connections"`
	Requests      []Request             `json:"requests"`
	Intros        []IntroRequest        `json:"intro_requests"`
	Messages      []Message             `json:"messages"`
	Notifications []Notification        `json:"notifications"`
}
