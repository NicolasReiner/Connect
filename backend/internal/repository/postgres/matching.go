package postgres

import (
	"context"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

// LoadTargetProfiles reads all eligible targets and their mutual contacts in
// four set-based queries (targets, skills, interests, contacts).
func (db *DB) LoadTargetProfiles(ctx context.Context, communityID, requesterID, requestID uuid.UUID, excluded []uuid.UUID, policyVersion string, now time.Time, openIntrosPerContact int) ([]domain.TargetProfile, error) {
	rows, err := db.pool.Query(ctx, `
		SELECT u.id, u.display_name, p.headline, p.bio, u.created_at, p.updated_at,
		       LEAST(1.0, (
		         (p.headline <> '')::int + (p.bio <> '')::int + (p.timezone <> '')::int +
		         (p.availability <> '')::int + (p.avatar_url <> '')::int +
		         CASE WHEN EXISTS (SELECT 1 FROM user_skills us WHERE us.user_id = u.id) THEN 1 ELSE 0 END +
		         CASE WHEN EXISTS (SELECT 1 FROM user_interests ui WHERE ui.user_id = u.id) THEN 1 ELSE 0 END
		       ) / 7.0) AS completeness
		FROM memberships m
		JOIN users u ON u.id = m.user_id AND u.status = 'active'
		JOIN profiles p ON p.user_id = u.id
		WHERE m.community_id = $1 AND m.status = 'active' AND u.id <> $2
		  AND p.open_to_intros = true
		  AND (SELECT count(DISTINCT c.type) FROM consents c
		       WHERE c.user_id = u.id AND c.type IN ('profile_processing','network_processing')
		         AND c.policy_version = $3 AND c.revoked_at IS NULL) = 2
		  AND NOT (u.id = ANY($4))
		  AND NOT EXISTS (SELECT 1 FROM blocks b WHERE
		    (b.blocker_id = $2 AND b.blocked_id = u.id) OR (b.blocker_id = u.id AND b.blocked_id = $2))
		  AND NOT EXISTS (SELECT 1 FROM connections c WHERE c.status = 'accepted' AND
		    ((c.user_low_id = $2 AND c.user_high_id = u.id) OR
		     (c.user_high_id = $2 AND c.user_low_id = u.id)))
		ORDER BY u.created_at, u.id`,
		communityID, requesterID, policyVersion, excluded)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var targets []domain.TargetProfile
	byID := make(map[uuid.UUID]int)
	for rows.Next() {
		var t domain.TargetProfile
		if err := rows.Scan(&t.UserID, &t.DisplayName, &t.Headline, &t.Bio, &t.CreatedAt,
			&t.LastActivityAt, &t.Completeness); err != nil {
			return nil, mapError(err)
		}
		t.OpenToIntros = true
		byID[t.UserID] = len(targets)
		targets = append(targets, t)
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err)
	}
	if len(targets) == 0 {
		return targets, nil
	}
	if err := db.loadSkills(ctx, targets, byID); err != nil {
		return nil, err
	}
	if err := db.loadInterests(ctx, targets, byID); err != nil {
		return nil, err
	}
	if err := db.loadContacts(ctx, targets, byID, requesterID, policyVersion, now, openIntrosPerContact); err != nil {
		return nil, err
	}
	return targets, nil
}

func (db *DB) loadSkills(ctx context.Context, targets []domain.TargetProfile, byID map[uuid.UUID]int) error {
	ids := make([]uuid.UUID, 0, len(targets))
	for _, t := range targets {
		ids = append(ids, t.UserID)
	}
	rows, err := db.pool.Query(ctx, `
		SELECT us.user_id, s.id, s.canonical_name, us.level, us.years
		FROM user_skills us JOIN skills s ON s.id = us.skill_id
		WHERE us.user_id = ANY($1)`, ids)
	if err != nil {
		return mapError(err)
	}
	defer rows.Close()
	for rows.Next() {
		var userID uuid.UUID
		var skill domain.UserSkill
		if err := rows.Scan(&userID, &skill.SkillID, &skill.Name, &skill.Level, &skill.Years); err != nil {
			return mapError(err)
		}
		if idx, ok := byID[userID]; ok {
			targets[idx].Skills = append(targets[idx].Skills, skill)
		}
	}
	return mapError(rows.Err())
}

func (db *DB) loadInterests(ctx context.Context, targets []domain.TargetProfile, byID map[uuid.UUID]int) error {
	ids := make([]uuid.UUID, 0, len(targets))
	for _, t := range targets {
		ids = append(ids, t.UserID)
	}
	rows, err := db.pool.Query(ctx,
		`SELECT user_id, label FROM user_interests WHERE user_id = ANY($1)`, ids)
	if err != nil {
		return mapError(err)
	}
	defer rows.Close()
	for rows.Next() {
		var userID uuid.UUID
		var label string
		if err := rows.Scan(&userID, &label); err != nil {
			return mapError(err)
		}
		if idx, ok := byID[userID]; ok {
			targets[idx].Interests = append(targets[idx].Interests, label)
		}
	}
	return mapError(rows.Err())
}

func (db *DB) loadContacts(ctx context.Context, targets []domain.TargetProfile, byID map[uuid.UUID]int, requesterID uuid.UUID, policyVersion string, now time.Time, maxOpen int) error {
	ids := make([]uuid.UUID, 0, len(targets))
	for _, t := range targets {
		ids = append(ids, t.UserID)
	}
	rows, err := db.pool.Query(ctx, `
		SELECT e1.user_id AS target_id, e1.peer_id AS contact_id, cu.display_name,
		       ROUND((
		         0.7 * ((CASE WHEN e1.is_trusted THEN 1 ELSE 0 END +
		                 CASE WHEN e2.is_trusted THEN 1 ELSE 0 END)::numeric / 2)
		         + 0.3 * LEAST(EXTRACT(EPOCH FROM ($4::timestamptz - LEAST(e1.accepted_at, e2.accepted_at)))
		                       / (365 * 86400), 1)
		       )::numeric, 4)::float8 AS trust,
		       (SELECT count(*) FROM intro_requests ir
		        WHERE ir.mutual_contact_id = e1.peer_id AND ir.status = 'PENDING') AS open_intros
		FROM connection_edges e1
		JOIN connection_edges e2 ON e1.peer_id = e2.peer_id
		JOIN users cu ON cu.id = e1.peer_id AND cu.status = 'active'
		WHERE e1.user_id = ANY($1) AND e2.user_id = $2
		  AND e1.peer_id <> e1.user_id AND e1.peer_id <> $2
		  AND (SELECT count(DISTINCT c.type) FROM consents c
		       WHERE c.user_id = e1.peer_id AND c.type IN ('profile_processing','network_processing')
		         AND c.policy_version = $3 AND c.revoked_at IS NULL) = 2
		  AND (SELECT count(*) FROM intro_requests ir
		       WHERE ir.mutual_contact_id = e1.peer_id AND ir.status = 'PENDING') < $5
		  AND NOT EXISTS (SELECT 1 FROM blocks b WHERE
		    (b.blocker_id = e1.peer_id AND b.blocked_id IN ($2, e1.user_id)) OR
		    (b.blocked_id = e1.peer_id AND b.blocker_id IN ($2, e1.user_id)))
		ORDER BY e1.user_id, trust DESC, e1.peer_id`,
		ids, requesterID, policyVersion, now, maxOpen)
	if err != nil {
		return mapError(err)
	}
	defer rows.Close()
	for rows.Next() {
		var targetID uuid.UUID
		var contact domain.MutualContactCandidate
		if err := rows.Scan(&targetID, &contact.UserID, &contact.DisplayName,
			&contact.TrustScore, &contact.OpenIntros); err != nil {
			return mapError(err)
		}
		if idx, ok := byID[targetID]; ok {
			targets[idx].Contacts = append(targets[idx].Contacts, contact)
		}
	}
	return mapError(rows.Err())
}
