package postgres

import (
	"context"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ListConsents returns the latest record per consent type.
func (db *DB) ListConsents(ctx context.Context, userID uuid.UUID) ([]domain.Consent, error) {
	rows, err := db.pool.Query(ctx, `
		SELECT DISTINCT ON (type) id, user_id, type, policy_version, granted_at, revoked_at, source
		FROM consents WHERE user_id = $1
		ORDER BY type, granted_at DESC`, userID)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var consents []domain.Consent
	for rows.Next() {
		var c domain.Consent
		if err := rows.Scan(&c.ID, &c.UserID, &c.Type, &c.PolicyVersion,
			&c.GrantedAt, &c.RevokedAt, &c.Source); err != nil {
			return nil, mapError(err)
		}
		consents = append(consents, c)
	}
	return consents, mapError(rows.Err())
}

// HasRequiredConsents reports whether every required type is active for the
// current policy version.
func (db *DB) HasRequiredConsents(ctx context.Context, userID uuid.UUID, types []domain.ConsentType, policyVersion string) (bool, error) {
	var count int
	err := db.pool.QueryRow(ctx, `
		SELECT count(DISTINCT type) FROM consents
		WHERE user_id = $1 AND type = ANY($2) AND policy_version = $3 AND revoked_at IS NULL`,
		userID, types, policyVersion).Scan(&count)
	if err != nil {
		return false, mapError(err)
	}
	return count == len(types), nil
}

// GrantConsent appends a new consent and revokes older active records of the
// same type, preserving the full audit history.
func (db *DB) GrantConsent(ctx context.Context, c domain.Consent) error {
	return mapError(db.withTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE consents SET revoked_at = $3
			WHERE user_id = $1 AND type = $2 AND revoked_at IS NULL`,
			c.UserID, c.Type, c.GrantedAt); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO consents
			(id, user_id, type, policy_version, granted_at, source)
			VALUES ($1,$2,$3,$4,$5,$6)`,
			c.ID, c.UserID, c.Type, c.PolicyVersion, c.GrantedAt, c.Source)
		return err
	}))
}

// RevokeConsent revokes all active records of one type.
func (db *DB) RevokeConsent(ctx context.Context, userID uuid.UUID, consentType domain.ConsentType, now time.Time) (bool, error) {
	tag, err := db.pool.Exec(ctx, `UPDATE consents SET revoked_at = $3
		WHERE user_id = $1 AND type = $2 AND revoked_at IS NULL`, userID, consentType, now)
	if err != nil {
		return false, mapError(err)
	}
	return tag.RowsAffected() > 0, nil
}

// ApplyConsentRevocation cancels waiting intros that involve the user and
// notifies affected requesters. Chats stay readable.
func (db *DB) ApplyConsentRevocation(ctx context.Context, userID uuid.UUID, now time.Time) error {
	return mapError(db.withTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			UPDATE intro_requests ir SET status = 'CANCELLED', decided_at = $2
			FROM match_candidates mc, requests r
			WHERE ir.candidate_id = mc.id AND ir.request_id = r.id AND ir.status = 'PENDING'
			  AND (ir.mutual_contact_id = $1 OR mc.target_id = $1 OR r.requester_id = $1)`,
			userID, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE requests r SET status = 'INTRO_DECLINED', updated_at = $2
			WHERE r.requester_id <> $1 AND r.status = 'WAITING_FOR_INTRO'
			  AND NOT EXISTS (SELECT 1 FROM intro_requests ir
				WHERE ir.request_id = r.id AND ir.status = 'PENDING')`,
			userID, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE requests SET status = 'NO_MATCH', updated_at = $2
			WHERE requester_id = $1 AND status IN ('MATCHING', 'WAITING_FOR_INTRO')`,
			userID, now); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO notifications
			(id, user_id, type, entity_type, entity_id, payload, created_at)
			SELECT gen_random_uuid(), requester_id, 'consent_revoked', 'request', id,
			       jsonb_build_object('request_id', id::text), $2
			FROM requests WHERE requester_id = $1
			  AND status = 'NO_MATCH' AND updated_at = $2`, userID, now)
		return err
	}))
}
