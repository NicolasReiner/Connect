package postgres

import (
	"context"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// GetProfileBundle loads account, profile, skills and interests in one call.
func (db *DB) GetProfileBundle(ctx context.Context, userID uuid.UUID) (domain.UserProfile, error) {
	var result domain.UserProfile
	user, err := db.GetUserByID(ctx, userID)
	if err != nil {
		return result, err
	}
	result.User = user
	err = db.pool.QueryRow(ctx, `SELECT user_id, headline, bio, timezone, availability,
		avatar_url, open_to_intros, updated_at FROM profiles WHERE user_id = $1`,
		userID).Scan(&result.Profile.UserID, &result.Profile.Headline, &result.Profile.Bio,
		&result.Profile.Timezone, &result.Profile.Availability, &result.Profile.AvatarURL,
		&result.Profile.OpenToIntros, &result.Profile.UpdatedAt)
	if err != nil {
		return result, mapError(err)
	}
	rows, err := db.pool.Query(ctx, `SELECT s.id, s.canonical_name, us.level, us.years
		FROM user_skills us JOIN skills s ON s.id = us.skill_id
		WHERE us.user_id = $1 ORDER BY s.canonical_name`, userID)
	if err != nil {
		return result, mapError(err)
	}
	defer rows.Close()
	for rows.Next() {
		var skill domain.UserSkill
		if err := rows.Scan(&skill.SkillID, &skill.Name, &skill.Level, &skill.Years); err != nil {
			return result, mapError(err)
		}
		result.Skills = append(result.Skills, skill)
	}
	if err := rows.Err(); err != nil {
		return result, mapError(err)
	}
	rows, err = db.pool.Query(ctx,
		`SELECT label FROM user_interests WHERE user_id = $1 ORDER BY label`, userID)
	if err != nil {
		return result, mapError(err)
	}
	defer rows.Close()
	for rows.Next() {
		var label string
		if err := rows.Scan(&label); err != nil {
			return result, mapError(err)
		}
		result.Interests = append(result.Interests, label)
	}
	return result, mapError(rows.Err())
}

// UpsertProfile creates or replaces the profile row.
func (db *DB) UpsertProfile(ctx context.Context, p domain.Profile) error {
	_, err := db.pool.Exec(ctx, `INSERT INTO profiles
		(user_id, headline, bio, timezone, availability, avatar_url, open_to_intros, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		ON CONFLICT (user_id) DO UPDATE SET
		headline = EXCLUDED.headline, bio = EXCLUDED.bio, timezone = EXCLUDED.timezone,
		availability = EXCLUDED.availability, avatar_url = EXCLUDED.avatar_url,
		open_to_intros = EXCLUDED.open_to_intros, updated_at = EXCLUDED.updated_at`,
		p.UserID, p.Headline, p.Bio, p.Timezone, p.Availability, p.AvatarURL,
		p.OpenToIntros, p.UpdatedAt)
	return mapError(err)
}

// ReplaceSkills atomically replaces a user's skill set.
func (db *DB) ReplaceSkills(ctx context.Context, userID uuid.UUID, skills []domain.UserSkill) error {
	return mapError(db.withTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM user_skills WHERE user_id = $1`, userID); err != nil {
			return err
		}
		for _, skill := range skills {
			if _, err := tx.Exec(ctx, `INSERT INTO user_skills (user_id, skill_id, level, years)
				VALUES ($1,$2,$3,$4)`, userID, skill.SkillID, skill.Level, skill.Years); err != nil {
				return err
			}
		}
		return nil
	}))
}

// ReplaceInterests atomically replaces free-text interests.
func (db *DB) ReplaceInterests(ctx context.Context, userID uuid.UUID, labels []string) error {
	return mapError(db.withTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM user_interests WHERE user_id = $1`, userID); err != nil {
			return err
		}
		for _, label := range labels {
			if _, err := tx.Exec(ctx, `INSERT INTO user_interests (user_id, label)
				VALUES ($1,$2) ON CONFLICT DO NOTHING`, userID, label); err != nil {
				return err
			}
		}
		return nil
	}))
}

// SearchSkills returns catalog entries filtered by canonical name or alias.
func (db *DB) SearchSkills(ctx context.Context, query string, limit int) ([]domain.Skill, error) {
	rows, err := db.pool.Query(ctx, `SELECT id, canonical_name, aliases FROM skills
		WHERE $1 = '' OR canonical_name ILIKE '%' || $1 || '%'
		   OR EXISTS (SELECT 1 FROM unnest(aliases) a WHERE a ILIKE '%' || $1 || '%')
		ORDER BY canonical_name LIMIT $2`, query, limit)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var skills []domain.Skill
	for rows.Next() {
		var s domain.Skill
		if err := rows.Scan(&s.ID, &s.CanonicalName, &s.Aliases); err != nil {
			return nil, mapError(err)
		}
		skills = append(skills, s)
	}
	return skills, mapError(rows.Err())
}

// GetSkillsByIDs validates and loads a set of catalog skills.
func (db *DB) GetSkillsByIDs(ctx context.Context, ids []uuid.UUID) ([]domain.Skill, error) {
	rows, err := db.pool.Query(ctx,
		`SELECT id, canonical_name, aliases FROM skills WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var skills []domain.Skill
	for rows.Next() {
		var s domain.Skill
		if err := rows.Scan(&s.ID, &s.CanonicalName, &s.Aliases); err != nil {
			return nil, mapError(err)
		}
		skills = append(skills, s)
	}
	return skills, mapError(rows.Err())
}

// SearchMembers searches discoverable active members of one community.
func (db *DB) SearchMembers(ctx context.Context, communityID, requesterID uuid.UUID, query string, limit int) ([]domain.UserSummary, error) {
	rows, err := db.pool.Query(ctx, `
		SELECT u.id, u.display_name, p.headline, p.avatar_url
		FROM memberships m
		JOIN users u ON u.id = m.user_id AND u.status = 'active'
		JOIN profiles p ON p.user_id = u.id
		WHERE m.community_id = $1 AND m.status = 'active' AND u.id <> $2
		  AND (p.headline ILIKE '%' || $3 || '%' OR u.display_name ILIKE '%' || $3 || '%')
		  AND EXISTS (SELECT 1 FROM consents c WHERE c.user_id = u.id
			AND c.type = 'profile_discoverability' AND c.revoked_at IS NULL)
		  AND NOT EXISTS (SELECT 1 FROM blocks b WHERE
			(b.blocker_id = $2 AND b.blocked_id = u.id) OR (b.blocker_id = u.id AND b.blocked_id = $2))
		ORDER BY u.display_name LIMIT $4`, communityID, requesterID, query, limit)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var members []domain.UserSummary
	for rows.Next() {
		var m domain.UserSummary
		if err := rows.Scan(&m.ID, &m.DisplayName, &m.Headline, &m.AvatarURL); err != nil {
			return nil, mapError(err)
		}
		members = append(members, m)
	}
	return members, mapError(rows.Err())
}
