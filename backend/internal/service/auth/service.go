package auth

import (
	"context"
	"net/mail"
	"strings"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

// Store is the persistence contract needed by authentication.
type Store interface {
	CreateUserWithProfile(ctx context.Context, u domain.User, p domain.Profile) error
	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (domain.User, error)
	MarkEmailVerified(ctx context.Context, userID uuid.UUID, now time.Time) error
	UpdatePassword(ctx context.Context, userID uuid.UUID, hash string, now time.Time) error
	UpdateDisplayName(ctx context.Context, userID uuid.UUID, name string) error
	CreateSession(ctx context.Context, s domain.Session) error
	GetSessionByHash(ctx context.Context, hash string) (domain.Session, error)
	RevokeSessionByHash(ctx context.Context, hash string, now time.Time) error
	RevokeAllSessions(ctx context.Context, userID uuid.UUID, now time.Time) error
	CreateAuthToken(ctx context.Context, t domain.AuthToken) error
	ConsumeAuthToken(ctx context.Context, hash string, tokenType domain.AuthTokenType, now time.Time) (uuid.UUID, error)
	AppendAudit(ctx context.Context, event domain.AuditEvent) error
}

// AccessTokens issues and verifies JWT access tokens.
type AccessTokens interface {
	Issue(userID uuid.UUID, now time.Time) (string, time.Time, error)
	Parse(raw string) (uuid.UUID, error)
}

// Settings are the auth-relevant parts of validated configuration.
type Settings struct {
	AccessTTL           time.Duration
	RefreshTTL          time.Duration
	PasswordMinLength   int
	RequireVerification bool
	DevMode             bool
}

// Service implements authentication use cases.
type Service struct {
	store    Store
	hasher   PasswordHasher
	tokens   AccessTokens
	settings Settings
	now      func() time.Time
	newID    func() uuid.UUID
	newToken func() (string, string, error)
}

// NewService wires an auth service via constructor injection.
func NewService(store Store, hasher PasswordHasher, tokens AccessTokens, settings Settings) *Service {
	return &Service{
		store: store, hasher: hasher, tokens: tokens, settings: settings,
		now: time.Now, newID: uuid.New, newToken: RandomToken,
	}
}

// SetClock injects a deterministic clock for tests.
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// RegisterInput is the public registration payload.
type RegisterInput struct {
	Email       string
	Password    string
	DisplayName string
	UserAgent   string
}

// AuthResult carries tokens plus the current user. VerificationToken is only
// populated in dev mode because the MVP has no mail provider.
type AuthResult struct {
	User              domain.User
	AccessToken       string
	RefreshToken      string
	AccessExpiresAt   time.Time
	RefreshExpiresAt  time.Time
	VerificationToken string
}

// Register creates an account and an empty profile.
func (s *Service) Register(ctx context.Context, input RegisterInput) (AuthResult, error) {
	var result AuthResult
	email := strings.ToLower(strings.TrimSpace(input.Email))
	displayName := strings.TrimSpace(input.DisplayName)
	if err := s.validateRegistration(email, input.Password, displayName); err != nil {
		return result, err
	}
	_, err := s.store.GetUserByEmail(ctx, email)
	if err == nil {
		return result, domain.NewError(domain.CodeUserExists)
	}
	if domain.CodeOf(err) != domain.CodeNotFound {
		return result, err
	}
	hash, err := s.hasher.Hash(input.Password)
	if err != nil {
		return result, err
	}
	now := s.now().UTC()
	user := domain.User{
		ID: s.newID(), Email: email, PasswordHash: hash, DisplayName: displayName,
		Status: domain.UserActive, Locale: "de", CreatedAt: now,
	}
	profile := domain.Profile{
		UserID: user.ID, Timezone: "Europe/Berlin", OpenToIntros: true, UpdatedAt: now,
	}
	if !s.settings.RequireVerification {
		user.EmailVerifiedAt = &now
	}
	if err := s.store.CreateUserWithProfile(ctx, user, profile); err != nil {
		if domain.CodeOf(err) == domain.CodeConflict {
			return result, domain.NewError(domain.CodeUserExists)
		}
		return result, err
	}
	if s.settings.RequireVerification {
		raw, storeErr := s.storeToken(ctx, user.ID, domain.TokenVerifyEmail, now.Add(24*time.Hour))
		if storeErr != nil {
			return result, storeErr
		}
		if s.settings.DevMode {
			result.VerificationToken = raw
		}
		result.User = user
		return result, nil
	}
	result.User = user
	return s.issue(ctx, user, input.UserAgent, s.settings.RefreshTTL)
}

// Login authenticates an existing account and rotates a refresh session.
func (s *Service) Login(ctx context.Context, email, password, userAgent string) (AuthResult, error) {
	user, err := s.VerifyCredentials(ctx, email, password)
	if err != nil {
		return AuthResult{}, err
	}
	return s.issue(ctx, user, userAgent, s.settings.RefreshTTL)
}

// VerifyCredentials validates an e-mail/password pair without creating a
// session. Admin login uses it to check the admin role before a session exists.
func (s *Service) VerifyCredentials(ctx context.Context, email, password string) (domain.User, error) {
	user, err := s.store.GetUserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		if domain.CodeOf(err) == domain.CodeNotFound {
			return domain.User{}, domain.NewError(domain.CodeInvalidCreds)
		}
		return domain.User{}, err
	}
	if !s.hasher.Verify(password, user.PasswordHash) {
		return domain.User{}, domain.NewError(domain.CodeInvalidCreds)
	}
	if user.Status != domain.UserActive {
		return domain.User{}, domain.NewError(domain.CodeForbidden)
	}
	if s.settings.RequireVerification && !user.Verified() {
		return domain.User{}, domain.NewError(domain.CodeEmailUnverified)
	}
	return user, nil
}

// CreateSession stores a refresh session with an explicit lifetime and returns
// the raw token. The admin panel uses a shorter TTL than the mobile client.
func (s *Service) CreateSession(ctx context.Context, userID uuid.UUID, userAgent string, ttl time.Duration) (string, time.Time, error) {
	now := s.now().UTC()
	raw, hash, err := s.newToken()
	if err != nil {
		return "", time.Time{}, err
	}
	session := domain.Session{
		ID: s.newID(), UserID: userID, RefreshTokenHash: hash,
		ExpiresAt: now.Add(ttl), UserAgent: userAgent, CreatedAt: now,
	}
	if err := s.store.CreateSession(ctx, session); err != nil {
		return "", time.Time{}, err
	}
	return raw, session.ExpiresAt, nil
}

// AuthenticateSession resolves a raw session token to an active user. It is
// used by the server-rendered admin panel, where the token lives in an
// HttpOnly cookie instead of the Authorization header.
func (s *Service) AuthenticateSession(ctx context.Context, rawToken string) (domain.User, error) {
	now := s.now().UTC()
	if strings.TrimSpace(rawToken) == "" {
		return domain.User{}, domain.NewError(domain.CodeUnauthorized)
	}
	session, err := s.store.GetSessionByHash(ctx, HashToken(rawToken))
	if err != nil {
		if domain.CodeOf(err) == domain.CodeNotFound {
			return domain.User{}, domain.NewError(domain.CodeUnauthorized)
		}
		return domain.User{}, err
	}
	if session.RevokedAt != nil || !now.Before(session.ExpiresAt) {
		return domain.User{}, domain.NewError(domain.CodeUnauthorized)
	}
	user, err := s.store.GetUserByID(ctx, session.UserID)
	if err != nil || user.Status != domain.UserActive {
		return domain.User{}, domain.NewError(domain.CodeUnauthorized)
	}
	return user, nil
}

// VerifyEmail consumes a verification token and logs the user in.
func (s *Service) VerifyEmail(ctx context.Context, rawToken, userAgent string) (AuthResult, error) {
	var result AuthResult
	if strings.TrimSpace(rawToken) == "" {
		return result, domain.NewError(domain.CodeInvalidToken)
	}
	now := s.now().UTC()
	userID, err := s.store.ConsumeAuthToken(ctx, HashToken(rawToken), domain.TokenVerifyEmail, now)
	if err != nil {
		return result, err
	}
	if err := s.store.MarkEmailVerified(ctx, userID, now); err != nil {
		return result, err
	}
	user, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		return result, err
	}
	result.User = user
	return s.issue(ctx, user, userAgent, s.settings.RefreshTTL)
}

// Refresh rotates a refresh token and issues a new access token.
func (s *Service) Refresh(ctx context.Context, rawToken, userAgent string) (AuthResult, error) {
	var result AuthResult
	now := s.now().UTC()
	if strings.TrimSpace(rawToken) == "" {
		return result, domain.NewError(domain.CodeUnauthorized)
	}
	session, err := s.store.GetSessionByHash(ctx, HashToken(rawToken))
	if err != nil {
		if domain.CodeOf(err) == domain.CodeNotFound {
			return result, domain.NewError(domain.CodeUnauthorized)
		}
		return result, err
	}
	if session.RevokedAt != nil || !now.Before(session.ExpiresAt) {
		return result, domain.NewError(domain.CodeUnauthorized)
	}
	user, err := s.store.GetUserByID(ctx, session.UserID)
	if err != nil || user.Status != domain.UserActive {
		return result, domain.NewError(domain.CodeUnauthorized)
	}
	result.User = user
	issued, err := s.issue(ctx, user, userAgent, s.settings.RefreshTTL)
	if err != nil {
		return result, err
	}
	if err := s.store.RevokeSessionByHash(ctx, session.RefreshTokenHash, now); err != nil {
		return result, err
	}
	return issued, nil
}

// Logout revokes the presented refresh token.
func (s *Service) Logout(ctx context.Context, rawToken string) error {
	if strings.TrimSpace(rawToken) == "" {
		return nil
	}
	return s.store.RevokeSessionByHash(ctx, HashToken(rawToken), s.now().UTC())
}

// RequestPasswordReset creates a reset token. It always succeeds to avoid
// account enumeration; only dev mode exposes the token.
func (s *Service) RequestPasswordReset(ctx context.Context, email string) (string, error) {
	user, err := s.store.GetUserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		if domain.CodeOf(err) == domain.CodeNotFound {
			return "", nil
		}
		return "", err
	}
	if user.Status != domain.UserActive {
		return "", nil
	}
	raw, err := s.storeToken(ctx, user.ID, domain.TokenPasswordReset, s.now().UTC().Add(time.Hour))
	if err != nil {
		return "", err
	}
	if s.settings.DevMode {
		return raw, nil
	}
	return "", nil
}

// ConfirmPasswordReset validates the token and replaces the password.
func (s *Service) ConfirmPasswordReset(ctx context.Context, rawToken, newPassword string) error {
	if len(newPassword) < s.settings.PasswordMinLength {
		return domain.NewError(domain.CodeValidation)
	}
	now := s.now().UTC()
	userID, err := s.store.ConsumeAuthToken(ctx, HashToken(rawToken), domain.TokenPasswordReset, now)
	if err != nil {
		return err
	}
	hash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return err
	}
	if err := s.store.UpdatePassword(ctx, userID, hash, now); err != nil {
		return err
	}
	_ = s.store.AppendAudit(ctx, domain.AuditEvent{
		ID: s.newID(), ActorID: &userID, Action: "auth.password_reset",
		EntityType: "user", EntityID: userID, CreatedAt: now,
		Metadata: map[string]string{},
	})
	return nil
}

// Me returns the authenticated account.
func (s *Service) Me(ctx context.Context, userID uuid.UUID) (domain.User, error) {
	return s.store.GetUserByID(ctx, userID)
}

// UpdateDisplayName changes the visible account name.
func (s *Service) UpdateDisplayName(ctx context.Context, userID uuid.UUID, name string) (domain.User, error) {
	name = strings.TrimSpace(name)
	if len(name) < 2 || len(name) > 80 {
		return domain.User{}, domain.NewError(domain.CodeValidation)
	}
	if err := s.store.UpdateDisplayName(ctx, userID, name); err != nil {
		return domain.User{}, err
	}
	return s.store.GetUserByID(ctx, userID)
}

func (s *Service) issue(ctx context.Context, user domain.User, userAgent string, ttl time.Duration) (AuthResult, error) {
	var result AuthResult
	now := s.now().UTC()
	access, accessExpiry, err := s.tokens.Issue(user.ID, now)
	if err != nil {
		return result, err
	}
	rawRefresh, refreshExpires, err := s.CreateSession(ctx, user.ID, userAgent, ttl)
	if err != nil {
		return result, err
	}
	result.User = user
	result.AccessToken = access
	result.AccessExpiresAt = accessExpiry
	result.RefreshToken = rawRefresh
	result.RefreshExpiresAt = refreshExpires
	return result, nil
}

func (s *Service) storeToken(ctx context.Context, userID uuid.UUID, tokenType domain.AuthTokenType, expires time.Time) (string, error) {
	raw, hash, err := s.newToken()
	if err != nil {
		return "", err
	}
	now := s.now().UTC()
	token := domain.AuthToken{
		ID: s.newID(), UserID: userID, Type: tokenType, TokenHash: hash,
		ExpiresAt: expires, CreatedAt: now,
	}
	if err := s.store.CreateAuthToken(ctx, token); err != nil {
		return "", err
	}
	return raw, nil
}

func (s *Service) validateRegistration(email, password, displayName string) error {
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || !strings.Contains(email, ".") {
		return domain.NewError(domain.CodeValidation)
	}
	if len(displayName) < 2 || len(displayName) > 80 {
		return domain.NewError(domain.CodeValidation)
	}
	if len(password) < s.settings.PasswordMinLength || len(password) > 128 {
		return domain.NewError(domain.CodeValidation)
	}
	return nil
}
