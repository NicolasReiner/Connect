package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const adminReportColumns = `id, reporter_id, community_id, target_type, target_id, reason,
	status, created_at, resolved_at, resolved_by, COALESCE(resolution, ''),
	COALESCE(resolution_note, '')`

func scanAdminReport(row pgx.Row) (domain.AdminReport, error) {
	var report domain.AdminReport
	err := row.Scan(&report.ID, &report.ReporterID, &report.CommunityID, &report.TargetType,
		&report.TargetID, &report.Reason, &report.Status, &report.CreatedAt,
		&report.ResolvedAt, &report.ResolvedBy, &report.Resolution, &report.ResolutionNote)
	return report, mapError(err)
}

// ListAdminCommunities returns the communities in which the user has an active
// admin membership.
func (db *DB) ListAdminCommunities(ctx context.Context, userID uuid.UUID) ([]domain.Community, error) {
	rows, err := db.pool.Query(ctx, `
		SELECT c.id, c.name, c.slug, c.invite_policy, c.status, c.invite_rotated_at
		FROM memberships m
		JOIN communities c ON c.id = m.community_id
		WHERE m.user_id = $1 AND m.role = 'admin' AND m.status = 'active'
		  AND c.status = 'active'
		ORDER BY c.name`, userID)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var communities []domain.Community
	for rows.Next() {
		var community domain.Community
		if err := rows.Scan(&community.ID, &community.Name, &community.Slug,
			&community.InvitePolicy, &community.Status, &community.InviteRotatedAt); err != nil {
			return nil, mapError(err)
		}
		communities = append(communities, community)
	}
	return communities, mapError(rows.Err())
}

// HasAdminRole reports whether the user administers at least one active
// community.
func (db *DB) HasAdminRole(ctx context.Context, userID uuid.UUID) (bool, error) {
	var exists bool
	err := db.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM memberships m
			JOIN communities c ON c.id = m.community_id
			WHERE m.user_id = $1 AND m.role = 'admin' AND m.status = 'active'
			  AND c.status = 'active')`, userID).Scan(&exists)
	return exists, mapError(err)
}

// IsCommunityAdmin reports whether the user is an active admin of the given
// active community.
func (db *DB) IsCommunityAdmin(ctx context.Context, userID, communityID uuid.UUID) (bool, error) {
	var exists bool
	err := db.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM memberships m
			JOIN communities c ON c.id = m.community_id
			WHERE m.user_id = $1 AND m.community_id = $2 AND m.role = 'admin'
			  AND m.status = 'active' AND c.status = 'active')`,
		userID, communityID).Scan(&exists)
	return exists, mapError(err)
}

// GetInviteInfo returns the community name and the last rotation time.
func (db *DB) GetInviteInfo(ctx context.Context, communityID uuid.UUID) (domain.InviteInfo, error) {
	var info domain.InviteInfo
	err := db.pool.QueryRow(ctx, `
		SELECT id, name, invite_rotated_at FROM communities
		WHERE id = $1 AND status = 'active'`, communityID).
		Scan(&info.CommunityID, &info.CommunityName, &info.RotatedAt)
	return info, mapError(err)
}

// RotateInvite replaces the community's invite hash and writes the audit row in
// the same transaction. The raw code never reaches this layer.
func (db *DB) RotateInvite(ctx context.Context, communityID, adminID uuid.UUID, hash string, now time.Time) (domain.InviteInfo, error) {
	var info domain.InviteInfo
	err := db.withTx(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			UPDATE communities
			SET invite_code_hash = $2, invite_rotated_at = $3, invite_rotated_by = $4
			WHERE id = $1 AND status = 'active'
			RETURNING id, name, invite_rotated_at`,
			communityID, hash, now, adminID).
			Scan(&info.CommunityID, &info.CommunityName, &info.RotatedAt)
		if err != nil {
			return err
		}
		return insertAudit(ctx, tx, domain.AuditEvent{
			ID: uuid.New(), ActorID: &adminID, CommunityID: &communityID,
			Action: "admin.invite_rotated", EntityType: "community",
			EntityID: communityID, Metadata: map[string]string{}, CreatedAt: now,
		})
	})
	return info, mapError(err)
}

// ListReports returns one community's reports newest first.
func (db *DB) ListReports(ctx context.Context, communityID uuid.UUID, status string, before *time.Time, beforeID *uuid.UUID, limit int) ([]domain.AdminReport, error) {
	rows, err := db.pool.Query(ctx, `
		SELECT `+adminReportColumns+`
		FROM reports
		WHERE community_id = $1
		  AND ($2 = '' OR status = $2)
		  AND ($3::timestamptz IS NULL OR (created_at, id) < ($3::timestamptz, $4::uuid))
		ORDER BY created_at DESC, id DESC
		LIMIT $5`,
		communityID, status, before, beforeID, limit)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var reports []domain.AdminReport
	for rows.Next() {
		report, err := scanAdminReport(rows)
		if err != nil {
			return nil, err
		}
		reports = append(reports, report)
	}
	return reports, mapError(rows.Err())
}

// GetReport loads one report without an authorization decision.
func (db *DB) GetReport(ctx context.Context, reportID uuid.UUID) (domain.AdminReport, error) {
	return scanAdminReport(db.pool.QueryRow(ctx,
		`SELECT `+adminReportColumns+` FROM reports WHERE id = $1`, reportID))
}

// GetReportTarget loads exactly the reported object, never its surroundings.
func (db *DB) GetReportTarget(ctx context.Context, report domain.AdminReport) (domain.ReportTarget, error) {
	target := domain.ReportTarget{Type: report.TargetType}
	switch report.TargetType {
	case "request":
		var request domain.ReportedRequest
		err := db.pool.QueryRow(ctx, `
			SELECT id, text, status, created_at FROM requests
			WHERE id = $1 AND community_id = $2`,
			report.TargetID, report.CommunityID).
			Scan(&request.ID, &request.Text, &request.Status, &request.CreatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			target.Unavailable = true
			return target, nil
		}
		if err != nil {
			return target, mapError(err)
		}
		target.Request = &request
	case "user":
		var user domain.ReportedUser
		err := db.pool.QueryRow(ctx, `
			SELECT u.id, u.display_name, u.status
			FROM users u
			JOIN memberships m ON m.user_id = u.id
			WHERE u.id = $1 AND m.community_id = $2 AND m.status = 'active'
			  AND u.status <> 'deleted'`,
			report.TargetID, report.CommunityID).
			Scan(&user.ID, &user.DisplayName, &user.Status)
		if errors.Is(err, pgx.ErrNoRows) {
			target.Unavailable = true
			return target, nil
		}
		if err != nil {
			return target, mapError(err)
		}
		target.User = &user
	case "message":
		// Chat content is outside the community-admin MVP. The report remains
		// visible but cannot be resolved without a platform role.
		target.Unsupported = true
	default:
		target.Unavailable = true
	}
	return target, nil
}

// ResolveReport dismisses one open report and writes its audit row atomically.
// It returns resolved=false when another request already changed the status.
func (db *DB) ResolveReport(ctx context.Context, reportID, adminID uuid.UUID, note string, now time.Time) (domain.AdminReport, bool, error) {
	var report domain.AdminReport
	resolved := false
	err := db.withTx(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			UPDATE reports
			SET status = 'dismissed', resolution = 'dismissed', resolution_note = $2,
			    resolved_at = $3, resolved_by = $4
			WHERE id = $1 AND status = 'open'
			RETURNING `+adminReportColumns,
			reportID, note, now, adminID).
			Scan(&report.ID, &report.ReporterID, &report.CommunityID, &report.TargetType,
				&report.TargetID, &report.Reason, &report.Status, &report.CreatedAt,
				&report.ResolvedAt, &report.ResolvedBy, &report.Resolution, &report.ResolutionNote)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		resolved = true
		return insertAudit(ctx, tx, domain.AuditEvent{
			ID: uuid.New(), ActorID: &adminID, CommunityID: &report.CommunityID,
			Action: "admin.report_resolved", EntityType: "report", EntityID: report.ID,
			Metadata: map[string]string{"outcome": "dismissed"}, CreatedAt: now,
		})
	})
	return report, resolved, mapError(err)
}
