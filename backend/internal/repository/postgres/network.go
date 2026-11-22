package postgres

import (
	"context"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// CreateConnection creates a pending invitation. A previously declined edge
// may be reopened.
func (db *DB) CreateConnection(ctx context.Context, c domain.Connection) (domain.Connection, error) {
	low, high := c.UserLowID, c.UserHighID
	var result domain.Connection
	err := db.pool.QueryRow(ctx, `
		INSERT INTO connections (id, user_low_id, user_high_id, status, requested_by, is_trusted, created_at)
		VALUES ($1,$2,$3,'pending',$4,$5,$6)
		ON CONFLICT (user_low_id, user_high_id) DO UPDATE SET
			status = 'pending', requested_by = EXCLUDED.requested_by,
			created_at = EXCLUDED.created_at, accepted_at = NULL
		WHERE connections.status = 'declined'
		RETURNING id, user_low_id, user_high_id, status, requested_by, is_trusted, created_at, accepted_at`,
		c.ID, low, high, c.RequestedBy, c.IsTrusted, c.CreatedAt).
		Scan(&result.ID, &result.UserLowID, &result.UserHighID, &result.Status,
			&result.RequestedBy, &result.IsTrusted, &result.CreatedAt, &result.AcceptedAt)
	if err == pgx.ErrNoRows {
		return result, domain.NewError(domain.CodeAlreadyConnected)
	}
	return result, mapError(err)
}

// AcceptConnection confirms a pending invitation as the invited user.
func (db *DB) AcceptConnection(ctx context.Context, id, actor uuid.UUID, now time.Time) (domain.Connection, error) {
	return db.decideConnection(ctx, id, actor, "accepted", now)
}

// DeclineConnection rejects a pending invitation as the invited user.
func (db *DB) DeclineConnection(ctx context.Context, id, actor uuid.UUID, now time.Time) (domain.Connection, error) {
	return db.decideConnection(ctx, id, actor, "declined", now)
}

func (db *DB) decideConnection(ctx context.Context, id, actor uuid.UUID, status string, now time.Time) (domain.Connection, error) {
	var conn domain.Connection
	err := db.pool.QueryRow(ctx, `
		UPDATE connections SET status = $2,
			accepted_at = CASE WHEN $2 = 'accepted' THEN $3 ELSE accepted_at END
		WHERE id = $1 AND status = 'pending' AND requested_by <> $4
		  AND $4 IN (user_low_id, user_high_id)
		RETURNING id, user_low_id, user_high_id, status, requested_by, is_trusted, created_at, accepted_at`,
		id, status, now, actor).
		Scan(&conn.ID, &conn.UserLowID, &conn.UserHighID, &conn.Status,
			&conn.RequestedBy, &conn.IsTrusted, &conn.CreatedAt, &conn.AcceptedAt)
	if err == nil {
		return conn, nil
	}
	existing, getErr := db.getConnection(ctx, id)
	if getErr != nil {
		return conn, getErr
	}
	if !existing.Involves(actor) || existing.RequestedBy == actor {
		return conn, domain.NewError(domain.CodeForbidden)
	}
	return conn, domain.NewError(domain.CodeConflict)
}

func (db *DB) getConnection(ctx context.Context, id uuid.UUID) (domain.Connection, error) {
	var c domain.Connection
	err := db.pool.QueryRow(ctx, `SELECT id, user_low_id, user_high_id, status, requested_by,
		is_trusted, created_at, accepted_at FROM connections WHERE id = $1`, id).
		Scan(&c.ID, &c.UserLowID, &c.UserHighID, &c.Status, &c.RequestedBy,
			&c.IsTrusted, &c.CreatedAt, &c.AcceptedAt)
	return c, mapError(err)
}

// DeleteConnection removes an edge for either participant.
func (db *DB) DeleteConnection(ctx context.Context, id, actor uuid.UUID) error {
	tag, err := db.pool.Exec(ctx,
		`DELETE FROM connections WHERE id = $1 AND $2 IN (user_low_id, user_high_id)`,
		id, actor)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.NewError(domain.CodeNotFound)
	}
	return nil
}

// ListConnections returns every edge of the user with peer summaries.
func (db *DB) ListConnections(ctx context.Context, userID uuid.UUID) ([]domain.ConnectionView, error) {
	rows, err := db.pool.Query(ctx, `
		SELECT c.id, c.status, c.requested_by, c.is_trusted, c.created_at, c.accepted_at,
		       u.id, u.display_name, COALESCE(p.headline, ''), COALESCE(p.avatar_url, '')
		FROM connections c
		JOIN users u ON u.id = CASE WHEN c.user_low_id = $1 THEN c.user_high_id ELSE c.user_low_id END
		LEFT JOIN profiles p ON p.user_id = u.id
		WHERE $1 IN (c.user_low_id, c.user_high_id) AND u.status <> 'deleted'
		ORDER BY c.created_at DESC`, userID)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var views []domain.ConnectionView
	for rows.Next() {
		var v domain.ConnectionView
		if err := rows.Scan(&v.ID, &v.Status, &v.RequestedBy, &v.Trusted,
			&v.CreatedAt, &v.AcceptedAt, &v.Peer.ID, &v.Peer.DisplayName,
			&v.Peer.Headline, &v.Peer.AvatarURL); err != nil {
			return nil, mapError(err)
		}
		views = append(views, v)
	}
	return views, mapError(rows.Err())
}

// AreConnected reports an accepted connection between two users.
func (db *DB) AreConnected(ctx context.Context, a, b uuid.UUID) (bool, error) {
	low, high := ordered(a, b)
	var exists bool
	err := db.pool.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM connections WHERE user_low_id = $1 AND user_high_id = $2 AND status = 'accepted')`,
		low, high).Scan(&exists)
	return exists, mapError(err)
}

// IsBlocked reports a block in either direction.
func (db *DB) IsBlocked(ctx context.Context, a, b uuid.UUID) (bool, error) {
	var exists bool
	err := db.pool.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM blocks WHERE (blocker_id = $1 AND blocked_id = $2)
		OR (blocker_id = $2 AND blocked_id = $1))`, a, b).Scan(&exists)
	return exists, mapError(err)
}

// FindSharedCommunities returns the active communities both users belong to.
func (db *DB) FindSharedCommunities(ctx context.Context, a, b uuid.UUID) ([]uuid.UUID, error) {
	rows, err := db.pool.Query(ctx, `
		SELECT m1.community_id
		FROM memberships m1
		JOIN memberships m2 ON m2.community_id = m1.community_id
		JOIN communities c ON c.id = m1.community_id
		WHERE m1.user_id = $1 AND m2.user_id = $2
		  AND m1.status = 'active' AND m2.status = 'active' AND c.status = 'active'
		ORDER BY m1.community_id`, a, b)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var communities []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, mapError(err)
		}
		communities = append(communities, id)
	}
	return communities, mapError(rows.Err())
}

// GetRequestCommunity resolves the community a request belongs to.
func (db *DB) GetRequestCommunity(ctx context.Context, requestID uuid.UUID) (uuid.UUID, error) {
	var communityID uuid.UUID
	err := db.pool.QueryRow(ctx,
		`SELECT community_id FROM requests WHERE id = $1`, requestID).Scan(&communityID)
	return communityID, mapError(err)
}

// GetMessageCommunity resolves a chat message's community through its intro
// request.
func (db *DB) GetMessageCommunity(ctx context.Context, messageID uuid.UUID) (uuid.UUID, error) {
	var communityID uuid.UUID
	err := db.pool.QueryRow(ctx, `
		SELECT r.community_id
		FROM messages msg
		JOIN chats c ON c.id = msg.chat_id
		JOIN intro_requests ir ON ir.id = c.intro_request_id
		JOIN requests r ON r.id = ir.request_id
		WHERE msg.id = $1`, messageID).Scan(&communityID)
	return communityID, mapError(err)
}

// IsChatMember reports whether the user is still an active member of the
// message's chat.
func (db *DB) IsChatMember(ctx context.Context, messageID, userID uuid.UUID) (bool, error) {
	var exists bool
	err := db.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM messages msg
			JOIN chat_members cm ON cm.chat_id = msg.chat_id
			WHERE msg.id = $1 AND cm.user_id = $2 AND cm.left_at IS NULL)`,
		messageID, userID).Scan(&exists)
	return exists, mapError(err)
}

// BlockUser records a block, closes shared chats and cancels shared pending
// intros. It never reveals the block to the blocked user.
func (db *DB) BlockUser(ctx context.Context, blockerID, blockedID uuid.UUID, now time.Time) error {
	return mapError(db.withTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO blocks (blocker_id, blocked_id, created_at)
			VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, blockerID, blockedID, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE chats SET status = 'closed', closed_at = $3
			WHERE status = 'active'
			  AND EXISTS (SELECT 1 FROM chat_members WHERE chat_id = chats.id AND user_id = $1)
			  AND EXISTS (SELECT 1 FROM chat_members WHERE chat_id = chats.id AND user_id = $2)`,
			blockerID, blockedID, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE requests r SET status = 'CANCELLED', updated_at = $1
			FROM chats c JOIN intro_requests ir ON ir.id = c.intro_request_id
			WHERE ir.request_id = r.id AND c.status = 'closed' AND c.closed_at = $1
			  AND r.status = 'CHAT_ACTIVE'`, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE intro_requests ir SET status = 'CANCELLED', decided_at = $3
			FROM match_candidates mc, requests r
			WHERE ir.candidate_id = mc.id AND ir.request_id = r.id AND ir.status = 'PENDING'
			  AND ((ir.mutual_contact_id = $1 AND (mc.target_id = $2 OR r.requester_id = $2))
			    OR (ir.mutual_contact_id = $2 AND (mc.target_id = $1 OR r.requester_id = $1))
			    OR (r.requester_id = $1 AND mc.target_id = $2)
			    OR (r.requester_id = $2 AND mc.target_id = $1))`,
			blockerID, blockedID, now); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE requests r SET status = 'INTRO_DECLINED', updated_at = $1
			WHERE r.status = 'WAITING_FOR_INTRO' AND EXISTS (
				SELECT 1 FROM intro_requests ir
				WHERE ir.request_id = r.id AND ir.status = 'CANCELLED' AND ir.decided_at = $1)`,
			now)
		return err
	}))
}

// UnblockUser removes a block.
func (db *DB) UnblockUser(ctx context.Context, blockerID, blockedID uuid.UUID) error {
	_, err := db.pool.Exec(ctx, `DELETE FROM blocks WHERE blocker_id = $1 AND blocked_id = $2`,
		blockerID, blockedID)
	return mapError(err)
}

func ordered(a, b uuid.UUID) (uuid.UUID, uuid.UUID) {
	if a.String() < b.String() {
		return a, b
	}
	return b, a
}
