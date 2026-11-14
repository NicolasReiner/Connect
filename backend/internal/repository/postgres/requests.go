package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// SaveNewRequest atomically stores a request, its match, intro and the
// notification for the mutual contact.
func (db *DB) SaveNewRequest(ctx context.Context, req domain.Request, candidate *domain.MatchCandidate, intro *domain.IntroRequest, notification *domain.Notification) error {
	return mapError(db.withTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO requests
			(id, requester_id, community_id, text, status, attempts, created_at, updated_at, expires_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
			req.ID, req.RequesterID, req.CommunityID, req.Text, req.Status,
			req.Attempts, req.CreatedAt, req.UpdatedAt, req.ExpiresAt); err != nil {
			return err
		}
		if candidate != nil {
			if err := insertCandidate(ctx, tx, *candidate); err != nil {
				return err
			}
		}
		if intro != nil {
			if _, err := tx.Exec(ctx, `INSERT INTO intro_requests
				(id, request_id, candidate_id, mutual_contact_id, status, message, created_at, expires_at)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
				intro.ID, intro.RequestID, intro.CandidateID, intro.MutualContactID,
				intro.Status, intro.Message, intro.CreatedAt, intro.ExpiresAt); err != nil {
				return err
			}
		}
		if notification != nil {
			return insertNotification(ctx, tx, *notification)
		}
		return nil
	}))
}

// SaveRematch atomically advances a rematchable request and stores the next
// proposal. A concurrent rematch fails atomically.
func (db *DB) SaveRematch(ctx context.Context, req domain.Request, candidate domain.MatchCandidate, intro *domain.IntroRequest, notification domain.Notification) error {
	return mapError(db.withTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE requests SET status = $3, attempts = $4,
			updated_at = $5, expires_at = $6
			WHERE id = $1 AND requester_id = $2
			  AND status IN ('NO_MATCH', 'INTRO_DECLINED', 'EXPIRED')`,
			req.ID, req.RequesterID, req.Status, req.Attempts, req.UpdatedAt, req.ExpiresAt)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return domain.NewError(domain.CodeConflict)
		}
		if err := insertCandidate(ctx, tx, candidate); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO intro_requests
			(id, request_id, candidate_id, mutual_contact_id, status, message, created_at, expires_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			intro.ID, intro.RequestID, intro.CandidateID, intro.MutualContactID,
			intro.Status, intro.Message, intro.CreatedAt, intro.ExpiresAt); err != nil {
			return err
		}
		return insertNotification(ctx, tx, notification)
	}))
}

func insertCandidate(ctx context.Context, tx pgx.Tx, c domain.MatchCandidate) error {
	reasons, err := json.Marshal(c.Reasons)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO match_candidates
		(id, request_id, target_id, mutual_contact_id, score, score_version, reasons, matched_skills, status, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		c.ID, c.RequestID, c.TargetID, c.MutualContactID, c.Score, c.ScoreVersion,
		reasons, c.MatchedSkills, c.Status, c.CreatedAt)
	return err
}

func insertNotification(ctx context.Context, tx pgx.Tx, n domain.Notification) error {
	payload, err := json.Marshal(n.Payload)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO notifications
		(id, user_id, type, entity_type, entity_id, payload, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		n.ID, n.UserID, n.Type, n.EntityType, n.EntityID, payload, n.CreatedAt)
	return err
}

// GetRequest loads a request by ID.
func (db *DB) GetRequest(ctx context.Context, id uuid.UUID) (domain.Request, error) {
	var r domain.Request
	err := db.pool.QueryRow(ctx, `SELECT id, requester_id, community_id, text, status,
		attempts, created_at, updated_at, expires_at, completed_at
		FROM requests WHERE id = $1`, id).
		Scan(&r.ID, &r.RequesterID, &r.CommunityID, &r.Text, &r.Status,
			&r.Attempts, &r.CreatedAt, &r.UpdatedAt, &r.ExpiresAt, &r.CompletedAt)
	return r, mapError(err)
}

// ListRequests returns the requester's requests, newest first.
func (db *DB) ListRequests(ctx context.Context, requesterID uuid.UUID, limit int, before *time.Time) ([]domain.RequestListItem, error) {
	query := `SELECT id, text, status, created_at, expires_at FROM requests
		WHERE requester_id = $1`
	args := []any{requesterID, limit}
	if before != nil {
		query += ` AND created_at < $3`
		args = append(args, *before)
	}
	query += ` ORDER BY created_at DESC LIMIT $2`
	rows, err := db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var items []domain.RequestListItem
	for rows.Next() {
		var item domain.RequestListItem
		if err := rows.Scan(&item.ID, &item.Text, &item.Status, &item.CreatedAt, &item.ExpiresAt); err != nil {
			return nil, mapError(err)
		}
		items = append(items, item)
	}
	return items, mapError(rows.Err())
}

// CountOpenRequests counts requests consuming the open-request quota.
func (db *DB) CountOpenRequests(ctx context.Context, requesterID uuid.UUID) (int, error) {
	var count int
	err := db.pool.QueryRow(ctx, `SELECT count(*) FROM requests
		WHERE requester_id = $1 AND status IN ('SUBMITTED','MATCHING','WAITING_FOR_INTRO','CHAT_ACTIVE')`,
		requesterID).Scan(&count)
	return count, mapError(err)
}

// CountRequestsSince counts requests created at or after the given instant.
func (db *DB) CountRequestsSince(ctx context.Context, requesterID uuid.UUID, since time.Time) (int, error) {
	var count int
	err := db.pool.QueryRow(ctx,
		`SELECT count(*) FROM requests WHERE requester_id = $1 AND created_at >= $2`,
		requesterID, since).Scan(&count)
	return count, mapError(err)
}

// ListAttemptedTargets returns every target already proposed for a request.
func (db *DB) ListAttemptedTargets(ctx context.Context, requestID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := db.pool.Query(ctx,
		`SELECT target_id FROM match_candidates WHERE request_id = $1`, requestID)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, mapError(err)
		}
		ids = append(ids, id)
	}
	return ids, mapError(rows.Err())
}

// ListRecentlyRejectedTargets returns targets rejected or expired for any of
// the requester's requests inside the cooldown window.
func (db *DB) ListRecentlyRejectedTargets(ctx context.Context, requesterID uuid.UUID, since time.Time) ([]uuid.UUID, error) {
	rows, err := db.pool.Query(ctx, `
		SELECT DISTINCT mc.target_id
		FROM intro_requests ir
		JOIN match_candidates mc ON mc.id = ir.candidate_id
		JOIN requests r ON r.id = ir.request_id
		WHERE r.requester_id = $1 AND ir.status IN ('DECLINED', 'EXPIRED', 'CANCELLED')
		  AND ir.decided_at >= $2`, requesterID, since)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, mapError(err)
		}
		ids = append(ids, id)
	}
	return ids, mapError(rows.Err())
}

// GetLatestCandidate returns the most recent proposal for a request.
func (db *DB) GetLatestCandidate(ctx context.Context, requestID uuid.UUID) (*domain.MatchCandidate, error) {
	var c domain.MatchCandidate
	var reasons []byte
	err := db.pool.QueryRow(ctx, `SELECT id, request_id, target_id, mutual_contact_id,
		score, score_version, reasons, matched_skills, status, created_at
		FROM match_candidates WHERE request_id = $1 ORDER BY created_at DESC LIMIT 1`,
		requestID).Scan(&c.ID, &c.RequestID, &c.TargetID, &c.MutualContactID,
		&c.Score, &c.ScoreVersion, &reasons, &c.MatchedSkills, &c.Status, &c.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, mapError(err)
	}
	if err := json.Unmarshal(reasons, &c.Reasons); err != nil {
		return nil, err
	}
	return &c, nil
}

// GetIntroByCandidate loads the intro belonging to a candidate.
func (db *DB) GetIntroByCandidate(ctx context.Context, candidateID uuid.UUID) (*domain.IntroRequest, error) {
	var i domain.IntroRequest
	err := db.pool.QueryRow(ctx, `SELECT id, request_id, candidate_id, mutual_contact_id,
		status, message, decline_reason, created_at, expires_at, decided_at
		FROM intro_requests WHERE candidate_id = $1`, candidateID).
		Scan(&i.ID, &i.RequestID, &i.CandidateID, &i.MutualContactID, &i.Status,
			&i.Message, &i.DeclineReason, &i.CreatedAt, &i.ExpiresAt, &i.DecidedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &i, mapError(err)
}

// GetUserSummary loads the public projection of a user.
func (db *DB) GetUserSummary(ctx context.Context, userID uuid.UUID) (domain.UserSummary, error) {
	var s domain.UserSummary
	err := db.pool.QueryRow(ctx, `SELECT u.id, u.display_name,
		COALESCE(p.headline, ''), COALESCE(p.avatar_url, '')
		FROM users u LEFT JOIN profiles p ON p.user_id = u.id
		WHERE u.id = $1 AND u.status <> 'deleted'`, userID).
		Scan(&s.ID, &s.DisplayName, &s.Headline, &s.AvatarURL)
	return s, mapError(err)
}

// UpdateRequestStatus performs an atomic expected-state transition.
func (db *DB) UpdateRequestStatus(ctx context.Context, id uuid.UUID, from []domain.RequestStatus, to domain.RequestStatus, now time.Time) error {
	tag, err := db.pool.Exec(ctx,
		`UPDATE requests SET status = $3, updated_at = $4 WHERE id = $1 AND status = ANY($2)`,
		id, from, to, now)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.NewError(domain.CodeConflict)
	}
	return nil
}

// UpdateRequestAttempt records a rematch attempt without creating a new
// proposal (used when the next matching run has no candidate).
func (db *DB) UpdateRequestAttempt(ctx context.Context, id, requesterID uuid.UUID, from []domain.RequestStatus, to domain.RequestStatus, attempts int, expiresAt *time.Time, now time.Time) error {
	tag, err := db.pool.Exec(ctx, `UPDATE requests SET status = $4, attempts = $5,
		updated_at = $6, expires_at = $7
		WHERE id = $1 AND requester_id = $2 AND status = ANY($3)`,
		id, requesterID, from, to, attempts, now, expiresAt)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.NewError(domain.CodeConflict)
	}
	return nil
}

// CancelRequest cancels a requester's request and its pending intro.
func (db *DB) CancelRequest(ctx context.Context, id, requesterID uuid.UUID, now time.Time) error {
	return mapError(db.withTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE requests SET status = 'CANCELLED', updated_at = $3
			WHERE id = $1 AND requester_id = $2
			  AND status IN ('SUBMITTED','MATCHING','WAITING_FOR_INTRO','CHAT_ACTIVE')`,
			id, requesterID, now)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return domain.NewError(domain.CodeConflict)
		}
		if _, err := tx.Exec(ctx, `UPDATE intro_requests SET status = 'CANCELLED', decided_at = $2
			WHERE request_id = $1 AND status = 'PENDING'`, id, now); err != nil {
			return err
		}
		if err := blockAcceptedDealsOfRequest(ctx, tx, id, now); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE chats SET status = 'closed', closed_at = $2
			WHERE intro_request_id IN (SELECT id FROM intro_requests WHERE request_id = $1)
			  AND status = 'active'`, id, now)
		return err
	}))
}

// CompleteRequest marks a chat request as completed and closes the chat.
func (db *DB) CompleteRequest(ctx context.Context, id, requesterID uuid.UUID, now time.Time) error {
	return mapError(db.withTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE requests SET status = 'COMPLETED', updated_at = $3,
			completed_at = $3 WHERE id = $1 AND requester_id = $2 AND status = 'CHAT_ACTIVE'`,
			id, requesterID, now)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return domain.NewError(domain.CodeConflict)
		}
		if err := blockAcceptedDealsOfRequest(ctx, tx, id, now); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE chats SET status = 'completed', closed_at = $2
			WHERE intro_request_id IN (SELECT id FROM intro_requests WHERE request_id = $1)
			  AND status = 'active'`, id, now)
		return err
	}))
}
