// Package config loads and validates all runtime configuration from the
// environment. It is the only place in the backend allowed to read os.Getenv.
package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Matching holds the explainable scoring weights used by the matcher.
type Matching struct {
	WeightSkill        float64
	WeightTrust        float64
	WeightFreshness    float64
	WeightCompleteness float64
	FreshnessHalfLife  time.Duration
	ScoreVersion       string
	MaxAttempts        int
	RejectedCooldown   time.Duration
	IntroExpiry        time.Duration
	MinCommunitySize   int
	// SemanticScoreVersion labels matches ranked with embeddings.
	SemanticScoreVersion string
	// MinSimilarity is the request/profile similarity (best single profile
	// field) below which a target is ignored. Calibrated on the demo data with
	// paraphrase-multilingual: fitting profiles scored 0.51-0.61, the best
	// unrelated ones 0.40-0.43.
	MinSimilarity float64
	// SkillSimilarity is the request/skill similarity needed to cite a skill.
	SkillSimilarity float64
}

// Embedding configures the local embedding model used by the matcher.
type Embedding struct {
	Enabled bool
	// OllamaURL must resolve to this host or a private network so that no
	// request or profile text ever leaves the deployment.
	OllamaURL string
	Model     string
	Timeout   time.Duration
	// CacheSize bounds how many embedded texts are kept in memory.
	CacheSize int
	// KeepAlive is how long Ollama keeps the model loaded after a call.
	KeepAlive string
	// WarmupTimeout bounds the startup call that loads the model; loading
	// from disk is much slower than a request against a loaded model.
	WarmupTimeout time.Duration
}

// Quotas contains anti-spam limits from the product plan.
type Quotas struct {
	OpenRequestsPerRequester int
	OpenIntrosPerContact     int
	RequestsPerDay           int
	MessagesPerMinute        int
	MaxMessageLength         int
	MaxRequestLength         int
	MaxChatMembers           int
	AutoCompleteAfter        time.Duration
}

// Points configures the virtual points used to agree on a price in a chat.
// Points are not money and can never be bought or paid out.
type Points struct {
	Enabled bool
	// StartBalance is granted once, when a user's account is first opened.
	StartBalance int
	// MaxOffer caps a single price offer.
	MaxOffer int
	// HistoryLimit bounds the ledger entries returned with the balance.
	HistoryLimit int
	// MaxNoteLength caps the optional note attached to an offer.
	MaxNoteLength int
}

// Config is the validated, injected application configuration.
type Config struct {
	PlatformName             string
	Port                     int
	DatabaseURL              string
	JWTSecret                string
	JWTIssuer                string
	AccessTokenTTL           time.Duration
	RefreshTokenTTL          time.Duration
	EnablePayments           bool
	DevMode                  bool
	RequireEmailVerification bool
	AppBaseURL               string
	ConsentPolicyVersion     string
	PasswordMinLength        int
	WorkerInterval           time.Duration
	AdminSessionTTL          time.Duration
	AdminCookieName          string
	AdminCookiePath          string
	AdminCookieSecure        bool
	Matching                 Matching
	Embedding                Embedding
	Quotas                   Quotas
	Points                   Points
	Messages                 map[string]string
}

// Load reads environment variables, applies safe defaults and validates the
// result. Invalid configuration fails fast instead of surfacing later.
func Load() (*Config, error) {
	cfg := &Config{
		PlatformName:             env("PLATFORM_NAME", "Connect"),
		DatabaseURL:              env("DATABASE_URL", ""),
		JWTSecret:                env("JWT_SECRET", ""),
		JWTIssuer:                env("JWT_ISSUER", "connect-api"),
		AccessTokenTTL:           envDuration("ACCESS_TOKEN_TTL", 15*time.Minute),
		RefreshTokenTTL:          envDuration("REFRESH_TOKEN_TTL", 30*24*time.Hour),
		EnablePayments:           envBool("ENABLE_PAYMENTS", false),
		DevMode:                  envBool("DEV_MODE", false),
		RequireEmailVerification: envBool("REQUIRE_EMAIL_VERIFICATION", true),
		AppBaseURL:               env("APP_BASE_URL", "http://localhost:3000"),
		ConsentPolicyVersion:     env("CONSENT_POLICY_VERSION", "2026-11-01"),
		PasswordMinLength:        envInt("PASSWORD_MIN_LENGTH", 12),
		WorkerInterval:           envDuration("WORKER_INTERVAL", time.Minute),
		AdminSessionTTL:          envDuration("ADMIN_SESSION_TTL", 8*time.Hour),
		AdminCookieName:          env("ADMIN_COOKIE_NAME", "__Host-admin_session"),
		AdminCookiePath:          env("ADMIN_COOKIE_PATH", "/"),
		AdminCookieSecure:        envBool("ADMIN_COOKIE_SECURE", true),
		Matching: Matching{
			WeightSkill:          envFloat("MATCH_WEIGHT_SKILL", 0.60),
			WeightTrust:          envFloat("MATCH_WEIGHT_TRUST", 0.25),
			WeightFreshness:      envFloat("MATCH_WEIGHT_FRESHNESS", 0.10),
			WeightCompleteness:   envFloat("MATCH_WEIGHT_COMPLETENESS", 0.05),
			FreshnessHalfLife:    envDuration("MATCH_FRESHNESS_HALF_LIFE", 30*24*time.Hour),
			ScoreVersion:         env("MATCH_SCORE_VERSION", "v1"),
			MaxAttempts:          envInt("MATCH_MAX_ATTEMPTS", 3),
			RejectedCooldown:     envDuration("MATCH_REJECTED_COOLDOWN", 30*24*time.Hour),
			IntroExpiry:          envDuration("INTRO_EXPIRY", 72*time.Hour),
			MinCommunitySize:     envInt("MATCH_MIN_COMMUNITY_SIZE", 10),
			SemanticScoreVersion: env("MATCH_SEMANTIC_SCORE_VERSION", "v2-embed"),
			MinSimilarity:        envFloat("MATCH_MIN_SIMILARITY", 0.45),
			SkillSimilarity:      envFloat("MATCH_SKILL_SIMILARITY", 0.40),
		},
		Embedding: Embedding{
			Enabled:       envBool("EMBEDDING_ENABLED", true),
			OllamaURL:     env("OLLAMA_URL", "http://localhost:11434"),
			Model:         env("EMBEDDING_MODEL", "paraphrase-multilingual"),
			Timeout:       envDuration("EMBEDDING_TIMEOUT", 5*time.Second),
			CacheSize:     envInt("EMBEDDING_CACHE_SIZE", 10000),
			KeepAlive:     env("EMBEDDING_KEEP_ALIVE", "60m"),
			WarmupTimeout: envDuration("EMBEDDING_WARMUP_TIMEOUT", 2*time.Minute),
		},
		Quotas: Quotas{
			OpenRequestsPerRequester: envInt("QUOTA_OPEN_REQUESTS", 3),
			OpenIntrosPerContact:     envInt("QUOTA_OPEN_INTROS_PER_CONTACT", 5),
			RequestsPerDay:           envInt("QUOTA_REQUESTS_PER_DAY", 5),
			MessagesPerMinute:        envInt("QUOTA_MESSAGES_PER_MINUTE", 30),
			MaxMessageLength:         envInt("MAX_MESSAGE_LENGTH", 4000),
			MaxRequestLength:         envInt("MAX_REQUEST_LENGTH", 280),
			MaxChatMembers:           envInt("MAX_CHAT_MEMBERS", 3),
			AutoCompleteAfter:        envDuration("AUTO_COMPLETE_AFTER", 14*24*time.Hour),
		},
		Points: Points{
			Enabled:       envBool("ENABLE_POINTS", true),
			StartBalance:  envInt("POINTS_START_BALANCE", 100),
			MaxOffer:      envInt("POINTS_MAX_OFFER", 1000),
			HistoryLimit:  envInt("POINTS_HISTORY_LIMIT", 20),
			MaxNoteLength: envInt("POINTS_MAX_NOTE_LENGTH", 280),
		},
	}
	port, err := envIntE("API_PORT", 8080)
	if err != nil {
		return nil, err
	}
	cfg.Port = port
	cfg.Messages = defaultMessages()
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) validate() error {
	if strings.TrimSpace(c.DatabaseURL) == "" {
		return fmt.Errorf("config: DATABASE_URL is required")
	}
	if len(c.JWTSecret) < 32 {
		return fmt.Errorf("config: JWT_SECRET must contain at least 32 characters")
	}
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("config: API_PORT must be between 1 and 65535")
	}
	if c.AdminSessionTTL <= 0 {
		return fmt.Errorf("config: ADMIN_SESSION_TTL must be positive")
	}
	if strings.TrimSpace(c.AdminCookieName) == "" || !strings.HasPrefix(c.AdminCookiePath, "/") {
		return fmt.Errorf("config: ADMIN_COOKIE_NAME and ADMIN_COOKIE_PATH must be set")
	}
	if strings.HasPrefix(c.AdminCookieName, "__Host-") &&
		(!c.AdminCookieSecure || c.AdminCookiePath != "/") {
		return fmt.Errorf("config: __Host- cookies require ADMIN_COOKIE_SECURE=true and ADMIN_COOKIE_PATH=/")
	}
	if c.PasswordMinLength < 8 {
		return fmt.Errorf("config: PASSWORD_MIN_LENGTH must be at least 8")
	}
	weights := c.Matching.WeightSkill + c.Matching.WeightTrust +
		c.Matching.WeightFreshness + c.Matching.WeightCompleteness
	if weights < 0.99 || weights > 1.01 {
		return fmt.Errorf("config: matching weights must sum to 1.0 (got %.2f)", weights)
	}
	if c.Matching.MaxAttempts < 1 {
		return fmt.Errorf("config: MATCH_MAX_ATTEMPTS must be positive")
	}
	if c.Quotas.MaxChatMembers != 3 {
		return fmt.Errorf("config: MAX_CHAT_MEMBERS must be 3 for the warm-intro MVP")
	}
	if c.Matching.MinSimilarity < 0 || c.Matching.MinSimilarity >= 1 ||
		c.Matching.SkillSimilarity < 0 || c.Matching.SkillSimilarity >= 1 {
		return fmt.Errorf("config: MATCH_MIN_SIMILARITY and MATCH_SKILL_SIMILARITY must be in [0, 1)")
	}
	if err := c.Points.validate(); err != nil {
		return err
	}
	return c.Embedding.validate()
}

func (p Points) validate() error {
	if p.StartBalance < 0 {
		return fmt.Errorf("config: POINTS_START_BALANCE must not be negative")
	}
	if p.MaxOffer < 1 {
		return fmt.Errorf("config: POINTS_MAX_OFFER must be positive")
	}
	if p.HistoryLimit < 1 || p.HistoryLimit > 100 {
		return fmt.Errorf("config: POINTS_HISTORY_LIMIT must be between 1 and 100")
	}
	if p.MaxNoteLength < 1 {
		return fmt.Errorf("config: POINTS_MAX_NOTE_LENGTH must be positive")
	}
	return nil
}

func (e Embedding) validate() error {
	if !e.Enabled {
		return nil
	}
	parsed, err := url.Parse(e.OllamaURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		return fmt.Errorf("config: OLLAMA_URL must be an http(s) URL")
	}
	if !isPrivateHost(parsed.Hostname()) {
		return fmt.Errorf("config: OLLAMA_URL must point to localhost or a private network host")
	}
	if strings.TrimSpace(e.Model) == "" || e.Timeout <= 0 || e.WarmupTimeout <= 0 || e.CacheSize < 1 {
		return fmt.Errorf("config: EMBEDDING_MODEL, EMBEDDING_TIMEOUT, EMBEDDING_WARMUP_TIMEOUT and EMBEDDING_CACHE_SIZE must be set")
	}
	return nil
}

// isPrivateHost accepts loopback and private IPs, "localhost", and
// single-label names such as a Docker Compose service ("ollama"), which can
// only resolve inside the deployment. Public domains are rejected.
func isPrivateHost(host string) bool {
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback() || ip.IsPrivate()
	}
	return host == "localhost" || !strings.Contains(host, ".")
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return parsed
}

func envInt(key string, fallback int) int {
	v, err := envIntE(key, fallback)
	if err != nil {
		return fallback
	}
	return v
}

func envIntE(key string, fallback int) (int, error) {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("config: %s must be an integer: %w", key, err)
	}
	return parsed, nil
}

func envFloat(key string, fallback float64) float64 {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	parsed, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return fallback
	}
	return parsed
}

func envDuration(key string, fallback time.Duration) time.Duration {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return parsed
}

func defaultMessages() map[string]string {
	return map[string]string{
		"VALIDATION_ERROR":        "Bitte überprüfe deine Eingaben.",
		"CONSENT_REQUIRED":        "Für das Matching sind beide erforderlichen Einwilligungen nötig.",
		"QUOTA_EXCEEDED":          "Du hast das Limit erreicht. Bitte versuche es später erneut.",
		"NO_MATCH":                "Wir haben noch keine passende Person mit gemeinsamem Kontakt gefunden.",
		"FORBIDDEN":               "Du darfst diese Aktion nicht ausführen.",
		"INTRO_ALREADY_DECIDED":   "Diese Einführung wurde bereits entschieden.",
		"INTRO_EXPIRED":           "Diese Einführung ist abgelaufen.",
		"RATE_LIMITED":            "Zu viele Anfragen. Bitte warte einen Moment.",
		"NOT_FOUND":               "Der angeforderte Inhalt wurde nicht gefunden.",
		"CONFLICT":                "Die Aktion widerspricht dem aktuellen Zustand.",
		"UNAUTHORIZED":            "Bitte melde dich erneut an.",
		"INVALID_CREDENTIALS":     "E-Mail oder Passwort ist nicht korrekt.",
		"EMAIL_NOT_VERIFIED":      "Bitte bestätige zuerst deine E-Mail-Adresse.",
		"USER_EXISTS":             "Diese E-Mail-Adresse ist bereits registriert.",
		"ALREADY_MEMBER":          "Du bist bereits Mitglied dieser Community.",
		"ALREADY_CONNECTED":       "Zwischen euch besteht bereits eine Verbindung oder Einladung.",
		"BLOCKED":                 "Diese Aktion ist nicht möglich.",
		"CHAT_CLOSED":             "Dieser Chat ist geschlossen.",
		"INVALID_TOKEN":           "Dieser Link ist ungültig oder abgelaufen.",
		"INVALID_INVITE":          "Der Einladungscode ist ungültig.",
		"COMMUNITY_TOO_SMALL":     "Die Community ist noch zu klein für verlässliches Matching.",
		"SELF_ACTION_NOT_ALLOWED": "Du kannst diese Aktion nicht an dir selbst ausführen.",
		"INTERNAL":                "Es ist ein unerwarteter Fehler aufgetreten.",
		"CHAT_SYSTEM_MESSAGE":     "Ihr wurdet über einen gemeinsamen Kontakt miteinander bekannt gemacht. Anliegen: {{request_text}}",
		"INSUFFICIENT_POINTS":     "Dafür reichen die Punkte nicht aus.",
		"DEAL_IN_PROGRESS":        "Es läuft ein angenommener Auftrag. Schließe ihn im Chat ab oder lass ihn vom Gegenüber ablehnen.",
		"OFFER_NOT_OPEN":          "Dieses Angebot ist nicht mehr offen.",
		"DEAL_OFFERED_MESSAGE":    "Neues Angebot: {{amount}} Punkte.",
		"DEAL_ACCEPTED_MESSAGE":   "Angebot über {{amount}} Punkte angenommen. Die Punkte sind reserviert.",
		"DEAL_DECLINED_MESSAGE":   "Angebot über {{amount}} Punkte abgelehnt.",
		"DEAL_WITHDRAWN_MESSAGE":  "Angebot über {{amount}} Punkte zurückgezogen.",
		"DEAL_COMPLETED_MESSAGE":  "Auftrag abgeschlossen: {{amount}} Punkte wurden übertragen. Der Chat ist geschlossen.",
		"CHAT_COMPLETED_MESSAGE":  "Der Chat wurde abgeschlossen.",
		"JOB_DECLINED_MESSAGE":    "Der Auftrag wurde abgelehnt. Der Chat ist geschlossen.",
	}
}
