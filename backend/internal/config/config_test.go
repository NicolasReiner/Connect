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
		"ADMIN_SESSION_TTL", "ADMIN_COOKIE_NAME", "ADMIN_COOKIE_PATH", "ADMIN_COOKIE_SECURE",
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
	if cfg.AdminSessionTTL != 8*time.Hour || cfg.AdminCookieName != "__Host-admin_session" ||
		cfg.AdminCookiePath != "/" || !cfg.AdminCookieSecure {
		t.Errorf("unexpected admin defaults: %+v", cfg)
	}
	for _, code := range []string{"CONSENT_REQUIRED", "NO_MATCH", "INTRO_EXPIRED", "CHAT_SYSTEM_MESSAGE",
		"INSUFFICIENT_POINTS", "DEAL_IN_PROGRESS", "OFFER_NOT_OPEN", "DEAL_OFFERED_MESSAGE",
		"DEAL_ACCEPTED_MESSAGE", "DEAL_DECLINED_MESSAGE", "DEAL_WITHDRAWN_MESSAGE",
		"DEAL_COMPLETED_MESSAGE", "CHAT_COMPLETED_MESSAGE", "JOB_DECLINED_MESSAGE"} {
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

func TestLoadEmbeddingDefaults(t *testing.T) {
	setRequired(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	e := cfg.Embedding
	if !e.Enabled || e.OllamaURL != "http://localhost:11434" || e.Model != "paraphrase-multilingual" ||
		e.KeepAlive != "60m" || e.WarmupTimeout != 2*time.Minute {
		t.Errorf("unexpected embedding defaults: %+v", e)
	}
	if cfg.Matching.MinSimilarity != 0.45 || cfg.Matching.SemanticScoreVersion != "v2-embed" {
		t.Errorf("unexpected semantic matching defaults: %+v", cfg.Matching)
	}
}

func TestLoadValidatesEmbedding(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{"loopback ip", map[string]string{"OLLAMA_URL": "http://127.0.0.1:11434"}, ""},
		{"private ip", map[string]string{"OLLAMA_URL": "http://10.0.0.5:11434"}, ""},
		{"compose service name", map[string]string{"OLLAMA_URL": "http://ollama:11434"}, ""},
		{"public domain", map[string]string{"OLLAMA_URL": "https://api.example.com"}, "private network"},
		{"public ip", map[string]string{"OLLAMA_URL": "http://8.8.8.8:11434"}, "private network"},
		{"not a url", map[string]string{"OLLAMA_URL": "ollama"}, "http(s) URL"},
		{"public url allowed when disabled", map[string]string{"OLLAMA_URL": "https://api.example.com", "EMBEDDING_ENABLED": "false"}, ""},
		{"empty model", map[string]string{"EMBEDDING_MODEL": " "}, "EMBEDDING_MODEL"},
		{"similarity out of range", map[string]string{"MATCH_MIN_SIMILARITY": "1.5"}, "MATCH_MIN_SIMILARITY"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setRequired(t)
			for key, value := range tt.env {
				t.Setenv(key, value)
			}
			_, err := Load()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Load() error = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Load() error = %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func TestLoadValidatesHostAdminCookie(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{"secure host cookie", map[string]string{}, ""},
		{"insecure host cookie", map[string]string{"ADMIN_COOKIE_SECURE": "false"}, "__Host-"},
		{"host cookie with path", map[string]string{"ADMIN_COOKIE_PATH": "/admin"}, "__Host-"},
		{"dev cookie", map[string]string{
			"ADMIN_COOKIE_NAME": "admin_session", "ADMIN_COOKIE_PATH": "/admin",
			"ADMIN_COOKIE_SECURE": "false",
		}, ""},
		{"empty name", map[string]string{"ADMIN_COOKIE_NAME": " "}, "ADMIN_COOKIE_NAME"},
		{"relative path", map[string]string{"ADMIN_COOKIE_PATH": "admin"}, "ADMIN_COOKIE_PATH"},
		{"non-positive ttl", map[string]string{"ADMIN_SESSION_TTL": "0s"}, "ADMIN_SESSION_TTL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setRequired(t)
			for key, value := range tt.env {
				t.Setenv(key, value)
			}
			_, err := Load()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Load() error = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Load() error = %v, want %q", err, tt.wantErr)
			}
		})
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

func TestLoadPointsDefaults(t *testing.T) {
	setRequired(t)
	for _, key := range []string{"ENABLE_POINTS", "POINTS_START_BALANCE", "POINTS_MAX_OFFER", "POINTS_HISTORY_LIMIT", "POINTS_MAX_NOTE_LENGTH"} {
		t.Setenv(key, "")
	}
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	want := Points{Enabled: true, StartBalance: 100, MaxOffer: 1000, HistoryLimit: 20, MaxNoteLength: 280}
	if cfg.Points != want {
		t.Errorf("Points = %+v, want %+v", cfg.Points, want)
	}
}

func TestLoadParsesPointsOverrides(t *testing.T) {
	setRequired(t)
	t.Setenv("ENABLE_POINTS", "false")
	t.Setenv("POINTS_START_BALANCE", "0")
	t.Setenv("POINTS_MAX_OFFER", "50")
	t.Setenv("POINTS_HISTORY_LIMIT", "5")
	t.Setenv("POINTS_MAX_NOTE_LENGTH", "80")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	want := Points{Enabled: false, StartBalance: 0, MaxOffer: 50, HistoryLimit: 5, MaxNoteLength: 80}
	if cfg.Points != want {
		t.Errorf("Points = %+v, want %+v", cfg.Points, want)
	}
}

func TestLoadValidatesPoints(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{name: "negative start balance", key: "POINTS_START_BALANCE", value: "-1"},
		{name: "zero max offer", key: "POINTS_MAX_OFFER", value: "0"},
		{name: "zero history limit", key: "POINTS_HISTORY_LIMIT", value: "0"},
		{name: "history limit above 100", key: "POINTS_HISTORY_LIMIT", value: "101"},
		{name: "zero note length", key: "POINTS_MAX_NOTE_LENGTH", value: "0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setRequired(t)
			t.Setenv(tt.key, tt.value)
			if _, err := Load(); err == nil || !strings.Contains(err.Error(), tt.key) {
				t.Fatalf("Load() error = %v, want %s validation error", err, tt.key)
			}
		})
	}
}
