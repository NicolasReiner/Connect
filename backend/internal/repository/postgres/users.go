package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const userColumns = `id, email, password_hash, display_name, status, locale,
	email_verified_at, created_at, deleted_at`

func scanUser(row pgx.Row) (domain.User, error) {
	var u domain.User
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.Status,
		&u.Locale, &u.EmailVerifiedAt, &u.CreatedAt, &u.DeletedAt)
	return u, mapError(err)
}

// CreateUserWithProfile atomically creates an account and its empty profile.
func (db *DB) CreateUserWithProfile(ctx context.Context, u domain.User, p domain.Profile) error {
	return mapError(db.withTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO users
			(id, email, password_hash, display_name, status, locale, email_verified_at, created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			u.ID, u.Email, u.PasswordHash, u.DisplayName, u.Status, u.Locale,
			u.EmailVerifiedAt, u.CreatedAt)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO profiles
			(user_id, headline, bio, timezone, availability, avatar_url, open_to_intros, updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			p.UserID, p.Headline, p.Bio, p.Timezone, p.Availability,
			p.AvatarURL, p.OpenToIntros, p.UpdatedAt)
		return err
	}))
}

// GetUserByID loads one account.
func (db *DB) GetUserByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	return scanUser(db.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE id = $1 AND status <> 'deleted'`, id))
}

// GetUserByEmail loads one account by case-insensitive e-mail.
func (db *DB) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	return scanUser(db.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE email = $1`, email))
}

// UpdatePassword replaces the password hash and revokes all refresh sessions.
func (db *DB) UpdatePassword(ctx context.Context, userID uuid.UUID, hash string, now time.Time) error {
	return mapError(db.withTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`UPDATE users SET password_hash = $2 WHERE id = $1 AND status = 'active'`,
			userID, hash)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return domain.NewError(domain.CodeNotFound)
		}
		_, err = tx.Exec(ctx,
			`UPDATE sessions SET revoked_at = $2 WHERE user_id = $1 AND revoked_at IS NULL`,
			userID, now)
		return err
	}))
}

// MarkEmailVerified confirms an account after token validation.
func (db *DB) MarkEmailVerified(ctx context.Context, userID uuid.UUID, now time.Time) error {
	tag, err := db.pool.Exec(ctx,
		`UPDATE users SET email_verified_at = COALESCE(email_verified_at, $2)
		 WHERE id = $1 AND status = 'active'`, userID, now)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.NewError(domain.CodeNotFound)
	}
	return nil
}

// SetUserStatus changes account state (active/suspended/deleted).
func (db *DB) SetUserStatus(ctx context.Context, userID uuid.UUID, status domain.UserStatus) error {
	tag, err := db.pool.Exec(ctx,
		`UPDATE users SET status = $2 WHERE id = $1`, userID, status)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.NewError(domain.CodeNotFound)
	}
	return nil
}

// UpdateDisplayName changes the visible name.
func (db *DB) UpdateDisplayName(ctx context.Context, userID uuid.UUID, name string) error {
	tag, err := db.pool.Exec(ctx,
		`UPDATE users SET display_name = $2 WHERE id = $1 AND status = 'active'`, userID, name)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.NewError(domain.CodeNotFound)
	}
	return nil
}

// CreateSession stores a hashed refresh token.
func (db *DB) CreateSession(ctx context.Context, s domain.Session) error {
	_, err := db.pool.Exec(ctx, `INSERT INTO sessions
		(id, user_id, refresh_token_hash, expires_at, user_agent, created_at)
		VALUES ($1,$2,$3,$4,$5,$6)`,
		s.ID, s.UserID, s.RefreshTokenHash, s.ExpiresAt, s.UserAgent, s.CreatedAt)
	return mapError(err)
}

// GetSessionByHash resolves a refresh token hash to its session.
func (db *DB) GetSessionByHash(ctx context.Context, hash string) (domain.Session, error) {
	var s domain.Session
	err := db.pool.QueryRow(ctx, `SELECT id, user_id, refresh_token_hash, expires_at,
		revoked_at, user_agent, created_at FROM sessions WHERE refresh_token_hash = $1`,
		hash).Scan(&s.ID, &s.UserID, &s.RefreshTokenHash, &s.ExpiresAt,
		&s.RevokedAt, &s.UserAgent, &s.CreatedAt)
	return s, mapError(err)
}

// RevokeSessionByHash invalidates one refresh token.
func (db *DB) RevokeSessionByHash(ctx context.Context, hash string, now time.Time) error {
	_, err := db.pool.Exec(ctx,
		`UPDATE sessions SET revoked_at = $2 WHERE refresh_token_hash = $1 AND revoked_at IS NULL`,
		hash, now)
	return mapError(err)
}

// RevokeAllSessions invalidates every active session of a user.
func (db *DB) RevokeAllSessions(ctx context.Context, userID uuid.UUID, now time.Time) error {
	_, err := db.pool.Exec(ctx,
		`UPDATE sessions SET revoked_at = $2 WHERE user_id = $1 AND revoked_at IS NULL`,
		userID, now)
	return mapError(err)
}

// CreateAuthToken stores a hashed single-use e-mail token.
func (db *DB) CreateAuthToken(ctx context.Context, t domain.AuthToken) error {
	_, err := db.pool.Exec(ctx, `INSERT INTO auth_tokens
		(id, user_id, type, token_hash, expires_at, created_at)
		VALUES ($1,$2,$3,$4,$5,$6)`,
		t.ID, t.UserID, t.Type, t.TokenHash, t.ExpiresAt, t.CreatedAt)
	return mapError(err)
}

// ConsumeAuthToken marks a token as used and returns its owner. Expired,
// unknown and already-used tokens all fail with INVALID_TOKEN.
func (db *DB) ConsumeAuthToken(ctx context.Context, hash string, tokenType domain.AuthTokenType, now time.Time) (uuid.UUID, error) {
	var userID uuid.UUID
	err := db.pool.QueryRow(ctx, `UPDATE auth_tokens
		SET used_at = $3
		WHERE token_hash = $1 AND type = $2 AND used_at IS NULL AND expires_at > $3
		RETURNING user_id`, hash, tokenType, now).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, domain.NewError(domain.CodeInvalidToken)
		}
		return uuid.Nil, mapError(err)
	}
	return userID, nil
}
