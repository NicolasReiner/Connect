package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ListNotifications returns notifications newest first.
func (db *DB) ListNotifications(ctx context.Context, userID uuid.UUID, limit int, before *time.Time) ([]domain.Notification, error) {
	query := `SELECT id, user_id, type, entity_type, entity_id, payload, read_at, created_at
		FROM notifications WHERE user_id = $1`
	args := []any{userID, limit}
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
	var items []domain.Notification
	for rows.Next() {
		var n domain.Notification
		var payload []byte
		if err := rows.Scan(&n.ID, &n.UserID, &n.Type, &n.EntityType, &n.EntityID,
			&payload, &n.ReadAt, &n.CreatedAt); err != nil {
			return nil, mapError(err)
		}
		if err := json.Unmarshal(payload, &n.Payload); err != nil {
			return nil, err
		}
		items = append(items, n)
	}
	return items, mapError(rows.Err())
}

// MarkNotificationRead marks one owned notification as read.
func (db *DB) MarkNotificationRead(ctx context.Context, id, userID uuid.UUID, now time.Time) error {
	tag, err := db.pool.Exec(ctx, `UPDATE notifications SET read_at = COALESCE(read_at, $3)
		WHERE id = $1 AND user_id = $2`, id, userID, now)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.NewError(domain.CodeNotFound)
	}
	return nil
}

// CountUnreadNotifications returns the badge count.
func (db *DB) CountUnreadNotifications(ctx context.Context, userID uuid.UUID) (int, error) {
	var count int
	err := db.pool.QueryRow(ctx,
		`SELECT count(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL`,
		userID).Scan(&count)
	return count, mapError(err)
}

// CreateReport stores a report and its audit entry.
func (db *DB) CreateReport(ctx context.Context, report domain.Report, now time.Time) error {
	return mapError(db.withTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO reports
			(id, reporter_id, target_type, target_id, reason, status, created_at)
			VALUES ($1,$2,$3,$4,$5,'open',$6)`,
			report.ID, report.ReporterID, report.TargetType, report.TargetID,
			report.Reason, report.CreatedAt); err != nil {
			return err
		}
		return appendAudit(ctx, tx, report.ReporterID, "report.created", report.TargetType,
			report.TargetID, map[string]string{"report_id": report.ID.String()}, now)
	}))
}

// AppendAudit writes a standalone append-only audit event.
func (db *DB) AppendAudit(ctx context.Context, event domain.AuditEvent) error {
	payload, err := json.Marshal(event.Metadata)
	if err != nil {
		return err
	}
	_, err = db.pool.Exec(ctx, `INSERT INTO audit_events
		(id, actor_id, action, entity_type, entity_id, metadata, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		event.ID, event.ActorID, event.Action, event.EntityType, event.EntityID,
		payload, event.CreatedAt)
	return mapError(err)
}

// ExportUserData assembles the typed GDPR export entirely from the database.
func (db *DB) ExportUserData(ctx context.Context, userID uuid.UUID, now time.Time) (domain.UserExport, error) {
	var export domain.UserExport
	export.ExportedAt = now
	user, err := db.GetUserByID(ctx, userID)
	if err != nil {
		return export, err
	}
	export.Account = domain.AccountExport{
		ID: user.ID, Email: user.Email, DisplayName: user.DisplayName,
		Status: user.Status, Locale: user.Locale,
		EmailVerifiedAt: user.EmailVerifiedAt, CreatedAt: user.CreatedAt,
	}
	profile, err := db.GetProfileBundle(ctx, userID)
	if err != nil {
		return export, err
	}
	export.Profile = profile.Profile
	export.Skills = profile.Skills
	export.Interests = profile.Interests
	export.Consents, err = db.ListConsents(ctx, userID)
	if err != nil {
		return export, err
	}
	export.Communities, err = db.ListMemberships(ctx, userID)
	if err != nil {
		return export, err
	}
	export.Connections, err = db.ListConnections(ctx, userID)
	if err != nil {
		return export, err
	}
	export.Requests, err = db.listAllRequests(ctx, userID)
	if err != nil {
		return export, err
	}
	export.Intros, err = db.listAllIntros(ctx, userID)
	if err != nil {
		return export, err
	}
	export.Messages, err = db.listOwnMessages(ctx, userID)
	if err != nil {
		return export, err
	}
	export.Notifications, err = db.ListNotifications(ctx, userID, 1000, nil)
	return export, err
}

func (db *DB) listAllRequests(ctx context.Context, userID uuid.UUID) ([]domain.Request, error) {
	rows, err := db.pool.Query(ctx, `SELECT id, requester_id, community_id, text, status, attempts,
		created_at, updated_at, expires_at, completed_at FROM requests
		WHERE requester_id = $1 ORDER BY created_at`, userID)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var items []domain.Request
	for rows.Next() {
		var r domain.Request
		if err := rows.Scan(&r.ID, &r.RequesterID, &r.CommunityID, &r.Text, &r.Status,
			&r.Attempts, &r.CreatedAt, &r.UpdatedAt, &r.ExpiresAt, &r.CompletedAt); err != nil {
			return nil, mapError(err)
		}
		items = append(items, r)
	}
	return items, mapError(rows.Err())
}

func (db *DB) listAllIntros(ctx context.Context, userID uuid.UUID) ([]domain.IntroRequest, error) {
	rows, err := db.pool.Query(ctx, `
		SELECT ir.id, ir.request_id, ir.candidate_id, ir.mutual_contact_id, ir.status,
		       ir.message, ir.decline_reason, ir.created_at, ir.expires_at, ir.decided_at
		FROM intro_requests ir
		JOIN match_candidates mc ON mc.id = ir.candidate_id
		JOIN requests r ON r.id = ir.request_id
		WHERE ir.mutual_contact_id = $1 OR mc.target_id = $1 OR r.requester_id = $1
		ORDER BY ir.created_at`, userID)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var items []domain.IntroRequest
	for rows.Next() {
		var i domain.IntroRequest
		if err := rows.Scan(&i.ID, &i.RequestID, &i.CandidateID, &i.MutualContactID,
			&i.Status, &i.Message, &i.DeclineReason, &i.CreatedAt, &i.ExpiresAt,
			&i.DecidedAt); err != nil {
			return nil, mapError(err)
		}
		items = append(items, i)
	}
	return items, mapError(rows.Err())
}

func (db *DB) listOwnMessages(ctx context.Context, userID uuid.UUID) ([]domain.Message, error) {
	rows, err := db.pool.Query(ctx, `SELECT id, chat_id, sender_id, type, body, created_at
		FROM messages WHERE sender_id = $1 ORDER BY created_at`, userID)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var items []domain.Message
	for rows.Next() {
		var m domain.Message
		if err := rows.Scan(&m.ID, &m.ChatID, &m.SenderID, &m.Type, &m.Body, &m.CreatedAt); err != nil {
			return nil, mapError(err)
		}
		items = append(items, m)
	}
	return items, mapError(rows.Err())
}

// AnonymizeAccount deletes or pseudonymizes all personal data while keeping
// aggregate history legally required for audit and consent proof.
func (db *DB) AnonymizeAccount(ctx context.Context, userID uuid.UUID, now time.Time) error {
	return mapError(db.withTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE users SET email = $2, password_hash = '',
			display_name = 'Gelöschtes Konto', status = 'deleted', deleted_at = $3
			WHERE id = $1`, userID, "deleted-"+userID.String()+"@invalid.local", now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE profiles SET headline = '', bio = '',
			availability = '', avatar_url = '', open_to_intros = false, updated_at = $2
			WHERE user_id = $1`, userID, now); err != nil {
			return err
		}
		if err := settleDealsOfUser(ctx, tx, userID, now); err != nil {
			return err
		}
		statements := []string{
			`UPDATE chat_deals SET note = NULL WHERE offered_by = $1`,
			`DELETE FROM user_skills WHERE user_id = $1`,
			`DELETE FROM user_interests WHERE user_id = $1`,
			`DELETE FROM connections WHERE user_low_id = $1 OR user_high_id = $1`,
			`DELETE FROM blocks WHERE blocker_id = $1 OR blocked_id = $1`,
			`DELETE FROM sessions WHERE user_id = $1`,
			`DELETE FROM auth_tokens WHERE user_id = $1`,
			`DELETE FROM notifications WHERE user_id = $1`,
			`DELETE FROM chat_members WHERE user_id = $1`,
			`DELETE FROM outbox_events WHERE payload->>'user_id' = $1::text`,
			`UPDATE messages SET sender_id = NULL, body = '[Nachricht anonymisiert]'
			 WHERE sender_id = $1`,
			`UPDATE requests SET text = '[Anliegen anonymisiert]', updated_at = now()
			 WHERE requester_id = $1`,
			`UPDATE reports SET reason = '[anonymisiert]' WHERE reporter_id = $1`,
			`UPDATE audit_events SET actor_id = NULL WHERE actor_id = $1`,
		}
		for _, statement := range statements {
			if _, err := tx.Exec(ctx, statement, userID); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `INSERT INTO audit_events
			(id, actor_id, action, entity_type, entity_id, metadata, created_at)
			VALUES ($1, NULL, 'account.deleted', 'user', $2, '{}', $3)`,
			uuid.New(), userID, now)
		return err
	}))
}
