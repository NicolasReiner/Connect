package auth

import (
	"testing"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

func TestTokenManagerIssueAndParse(t *testing.T) {
	manager := NewTokenManager("01234567890123456789012345678901", "connect-api", 15*time.Minute)
	userID := uuid.New()
	now := time.Now().UTC()
	token, expires, err := manager.Issue(userID, now)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	if !expires.Equal(now.Add(15 * time.Minute)) {
		t.Errorf("expires = %s, want %s", expires, now.Add(15*time.Minute))
	}
	parsed, err := manager.Parse(token)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if parsed != userID {
		t.Errorf("Parse() = %s, want %s", parsed, userID)
	}
}

func TestTokenManagerRejectsInvalidTokens(t *testing.T) {
	manager := NewTokenManager("01234567890123456789012345678901", "connect-api", 15*time.Minute)
	other := NewTokenManager("another-secret-with-at-least-32-chars", "connect-api", 15*time.Minute)
	token, _, _ := other.Issue(uuid.New(), time.Now().UTC())

	cases := map[string]string{
		"garbage":      "not-a-jwt",
		"wrong secret": token,
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := manager.Parse(raw); domain.CodeOf(err) != domain.CodeUnauthorized {
				t.Fatalf("Parse() error = %v, want UNAUTHORIZED", err)
			}
		})
	}
}

func TestTokenManagerRejectsExpiredToken(t *testing.T) {
	manager := NewTokenManager("01234567890123456789012345678901", "connect-api", time.Minute)
	token, _, _ := manager.Issue(uuid.New(), time.Now().Add(-2*time.Minute))
	if _, err := manager.Parse(token); domain.CodeOf(err) != domain.CodeUnauthorized {
		t.Fatalf("Parse() error = %v, want UNAUTHORIZED", err)
	}
}

func TestTokenManagerRejectsWrongIssuer(t *testing.T) {
	issuer := NewTokenManager("01234567890123456789012345678901", "other-issuer", time.Minute)
	token, _, _ := issuer.Issue(uuid.New(), time.Now().UTC())
	manager := NewTokenManager("01234567890123456789012345678901", "connect-api", time.Minute)
	if _, err := manager.Parse(token); domain.CodeOf(err) != domain.CodeUnauthorized {
		t.Fatalf("Parse() error = %v, want UNAUTHORIZED", err)
	}
}
