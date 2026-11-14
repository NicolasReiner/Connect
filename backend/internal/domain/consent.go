package domain

import "time"

// ConsentStatus is the current effective consent state for one type.
type ConsentStatus struct {
	Type          ConsentType `json:"type"`
	Required      bool        `json:"required"`
	Active        bool        `json:"active"`
	PolicyVersion string      `json:"policy_version,omitempty"`
	GrantedAt     *time.Time  `json:"granted_at,omitempty"`
	RevokedAt     *time.Time  `json:"revoked_at,omitempty"`
}
