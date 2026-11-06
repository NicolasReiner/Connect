package config

import (
	"strings"
	"testing"
	"time"
)

func setRequired(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_URL", "postgres://localhost/connect")
	t.Setenv("JWT_SECRET", "01234567890123456789012345678901")
}

func TestLoadDefaultsAndMessages(t *testing.T) {
	setRequired(t)
	for _, key := range []string{
		"API_PORT", "PLATFORM_NAME", "JWT_ISSUER", "ACCESS_TOKEN_TTL",
		"REFRESH_TOKEN_TTL", "ENABLE_PAYMENTS", "DEV_MODE", "REQUIRE_EMAIL_VERIFICATION",
		"APP_BASE_URL", "CONSENT_POLICY_VERSION", "PASSWORD_MIN_LENGTH", "WORKER_INTERVAL",
	} {
		t.Setenv(key, "")
	}
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.PlatformName != "Connect" {
		t.Errorf("PlatformName = %q, want Connect", cfg.PlatformName)
	}
	if cfg.Port != 8080 {
		t.Errorf("Port = %d, want 8080", cfg.Port)
	}
	if cfg.AccessTokenTTL != 15*time.Minute {
		t.Errorf("AccessTokenTTL = %s, want 15m", cfg.AccessTokenTTL)
	}
	if !cfg.RequireEmailVerification {
		t.Error("RequireEmailVerification should default to true")
	}
	if cfg.Quotas.MaxChatMembers != 3 {
		t.Errorf("MaxChatMembers = %d, want 3", cfg.Quotas.MaxChatMembers)
	}
	if cfg.Matching.WeightSkill != 0.60 || cfg.Matching.WeightTrust != 0.25 {
		t.Errorf("unexpected matching weights: %+v", cfg.Matching)
	}
	for _, code := range []string{"CONSENT_REQUIRED", "NO_MATCH", "INTRO_EXPIRED", "CHAT_SYSTEM_MESSAGE"} {
		if cfg.Messages[code] == "" {
			t.Errorf("message %q is empty", code)
		}
	}
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	setRequired(t)
	t.Setenv("DATABASE_URL", " ")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("Load() error = %v, want DATABASE_URL validation error", err)
	}
}

func TestLoadRequiresLongJWTSecret(t *testing.T) {
	setRequired(t)
	t.Setenv("JWT_SECRET", "too-short")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("Load() error = %v, want JWT_SECRET validation error", err)
	}
}

func TestLoadRejectsInvalidPort(t *testing.T) {
	setRequired(t)
	t.Setenv("API_PORT", "not-a-number")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "API_PORT") {
		t.Fatalf("Load() error = %v, want API_PORT validation error", err)
	}
}

func TestLoadRejectsInvalidWeights(t *testing.T) {
	setRequired(t)
	t.Setenv("MATCH_WEIGHT_SKILL", "0.9")
	t.Setenv("MATCH_WEIGHT_TRUST", "0.25")
	t.Setenv("MATCH_WEIGHT_FRESHNESS", "0.10")
	t.Setenv("MATCH_WEIGHT_COMPLETENESS", "0.05")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "sum to 1.0") {
		t.Fatalf("Load() error = %v, want weight validation error", err)
	}
}

func TestLoadRejectsChatMemberCountOtherThanThree(t *testing.T) {
	setRequired(t)
	t.Setenv("MAX_CHAT_MEMBERS", "4")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "MAX_CHAT_MEMBERS") {
		t.Fatalf("Load() error = %v, want MAX_CHAT_MEMBERS validation error", err)
	}
}

func TestLoadParsesOverrides(t *testing.T) {
	setRequired(t)
	t.Setenv("API_PORT", "9090")
	t.Setenv("DEV_MODE", "true")
	t.Setenv("ACCESS_TOKEN_TTL", "5m")
	t.Setenv("MATCH_MAX_ATTEMPTS", "4")
	t.Setenv("QUOTA_OPEN_REQUESTS", "7")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Port != 9090 || !cfg.DevMode || cfg.AccessTokenTTL != 5*time.Minute {
		t.Errorf("unexpected overrides: %+v", cfg)
	}
	if cfg.Matching.MaxAttempts != 4 || cfg.Quotas.OpenRequestsPerRequester != 7 {
		t.Errorf("unexpected numeric overrides: %+v %+v", cfg.Matching, cfg.Quotas)
	}
}
