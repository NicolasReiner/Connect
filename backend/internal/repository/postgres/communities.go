package postgres

import (
	"context"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ListMemberships returns all communities the user belongs to.
func (db *DB) ListMemberships(ctx context.Context, userID uuid.UUID) ([]domain.CommunityMembership, error) {
	rows, err := db.pool.Query(ctx, `
		SELECT c.id, c.name, c.slug, c.invite_policy, c.status, m.role, m.joined_at
		FROM memberships m JOIN communities c ON c.id = m.community_id
		WHERE m.user_id = $1 AND m.status = 'active' AND c.status = 'active'
		ORDER BY c.name`, userID)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var memberships []domain.CommunityMembership
	for rows.Next() {
		var m domain.CommunityMembership
		if err := rows.Scan(&m.Community.ID, &m.Community.Name, &m.Community.Slug,
			&m.Community.InvitePolicy, &m.Community.Status, &m.Role, &m.JoinedAt); err != nil {
			return nil, mapError(err)
		}
		memberships = append(memberships, m)
	}
	return memberships, mapError(rows.Err())
}

// FindCommunityByInviteHash resolves an invite code hash to a community.
func (db *DB) FindCommunityByInviteHash(ctx context.Context, hash string) (domain.Community, error) {
	var c domain.Community
	err := db.pool.QueryRow(ctx, `
		SELECT id, name, slug, invite_code_hash, invite_policy, status
		FROM communities WHERE invite_code_hash = $1 AND status = 'active'`, hash).
		Scan(&c.ID, &c.Name, &c.Slug, &c.InviteCodeHash, &c.InvitePolicy, &c.Status)
	return c, mapError(err)
}

// GetCommunity loads one community by ID.
func (db *DB) GetCommunity(ctx context.Context, id uuid.UUID) (domain.Community, error) {
	var c domain.Community
	err := db.pool.QueryRow(ctx, `
		SELECT id, name, slug, invite_code_hash, invite_policy, status
		FROM communities WHERE id = $1`, id).
		Scan(&c.ID, &c.Name, &c.Slug, &c.InviteCodeHash, &c.InvitePolicy, &c.Status)
	return c, mapError(err)
}

// AddMembership joins a user to a community. Rejoining after leaving is allowed.
func (db *DB) AddMembership(ctx context.Context, communityID, userID uuid.UUID, now time.Time) error {
	var existing string
	err := db.pool.QueryRow(ctx, `SELECT status FROM memberships
		WHERE community_id = $1 AND user_id = $2`, communityID, userID).Scan(&existing)
	if err == nil && existing == "active" {
		return domain.NewError(domain.CodeAlreadyMember)
	}
	if err != nil && err != pgx.ErrNoRows {
		return mapError(err)
	}
	_, err = db.pool.Exec(ctx, `INSERT INTO memberships
		(community_id, user_id, role, status, joined_at) VALUES ($1,$2,'member','active',$3)
		ON CONFLICT (community_id, user_id) DO UPDATE SET status = 'active', joined_at = $3`,
		communityID, userID, now)
	return mapError(err)
}

// IsActiveMember reports active community membership.
func (db *DB) IsActiveMember(ctx context.Context, communityID, userID uuid.UUID) (bool, error) {
	var exists bool
	err := db.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM memberships m JOIN communities c ON c.id = m.community_id
		WHERE m.community_id = $1 AND m.user_id = $2 AND m.status = 'active' AND c.status = 'active')`,
		communityID, userID).Scan(&exists)
	return exists, mapError(err)
}

// CountActiveMembers supports the small-community safety guard.
func (db *DB) CountActiveMembers(ctx context.Context, communityID uuid.UUID) (int, error) {
	var count int
	err := db.pool.QueryRow(ctx, `
		SELECT count(*) FROM memberships m JOIN users u ON u.id = m.user_id
		WHERE m.community_id = $1 AND m.status = 'active' AND u.status = 'active'`,
		communityID).Scan(&count)
	return count, mapError(err)
}
