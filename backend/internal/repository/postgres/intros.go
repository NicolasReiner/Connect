package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ListIntroInbox returns intros assigned to one mutual contact.
func (db *DB) ListIntroInbox(ctx context.Context, contactID uuid.UUID, status string, limit int, before *time.Time) ([]domain.IntroInboxItem, error) {
	query := `
		SELECT ir.id, requester.display_name, target.display_name, r.text,
		       ir.status, ir.created_at, ir.expires_at
		FROM intro_requests ir
		JOIN match_candidates mc ON mc.id = ir.candidate_id
		JOIN requests r ON r.id = ir.request_id
		JOIN users requester ON requester.id = r.requester_id
		JOIN users target ON target.id = mc.target_id
		WHERE ir.mutual_contact_id = $1`
	args := []any{contactID, limit}
	if status != "" {
		query += ` AND ir.status = $3`
		args = append(args, status)
	}
	if before != nil {
		query += ` AND ir.created_at < $4`
		args = append(args, *before)
	}
	query += ` ORDER BY ir.created_at DESC LIMIT $2`
	rows, err := db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var items []domain.IntroInboxItem
	for rows.Next() {
		var item domain.IntroInboxItem
		if err := rows.Scan(&item.ID, &item.RequesterName, &item.TargetName, &item.RequestText,
			&item.Status, &item.CreatedAt, &item.ExpiresAt); err != nil {
			return nil, mapError(err)
		}
		items = append(items, item)
	}
	return items, mapError(rows.Err())
}

// GetIntroDetail loads the full decision context. Authorization is enforced by
// the service because requester and contact receive different projections.
func (db *DB) GetIntroDetail(ctx context.Context, introID uuid.UUID) (domain.IntroDetail, error) {
	var detail domain.IntroDetail
	var reasons []byte
	err := db.pool.QueryRow(ctx, `
		SELECT ir.id, ir.request_id, ir.candidate_id, ir.mutual_contact_id, ir.status,
		       ir.message, ir.decline_reason, ir.created_at, ir.expires_at, ir.decided_at,
		       r.id, r.requester_id, r.community_id, r.text, r.status, r.attempts,
		       r.created_at, r.updated_at, r.expires_at, r.completed_at,
		       mc.score, mc.reasons, mc.matched_skills,
		       requester.id, requester.display_name, COALESCE(rp.headline, ''), COALESCE(rp.avatar_url, ''),
		       target.id, target.display_name, COALESCE(tp.headline, ''), COALESCE(tp.avatar_url, ''),
		       contact.id, contact.display_name, COALESCE(cp.headline, ''), COALESCE(cp.avatar_url, '')
		FROM intro_requests ir
		JOIN match_candidates mc ON mc.id = ir.candidate_id
		JOIN requests r ON r.id = ir.request_id
		JOIN users requester ON requester.id = r.requester_id
		LEFT JOIN profiles rp ON rp.user_id = requester.id
		JOIN users target ON target.id = mc.target_id
		LEFT JOIN profiles tp ON tp.user_id = target.id
		JOIN users contact ON contact.id = ir.mutual_contact_id
		LEFT JOIN profiles cp ON cp.user_id = contact.id
		WHERE ir.id = $1`, introID).
		Scan(&detail.Intro.ID, &detail.Intro.RequestID, &detail.Intro.CandidateID,
			&detail.Intro.MutualContactID, &detail.Intro.Status, &detail.Intro.Message,
			&detail.Intro.DeclineReason, &detail.Intro.CreatedAt, &detail.Intro.ExpiresAt,
			&detail.Intro.DecidedAt,
			&detail.Request.ID, &detail.Request.RequesterID, &detail.Request.CommunityID,
			&detail.Request.Text, &detail.Request.Status, &detail.Request.Attempts,
			&detail.Request.CreatedAt, &detail.Request.UpdatedAt, &detail.Request.ExpiresAt,
			&detail.Request.CompletedAt,
			&detail.Score, &reasons, &detail.MatchedSkills,
			&detail.Requester.ID, &detail.Requester.DisplayName, &detail.Requester.Headline, &detail.Requester.AvatarURL,
			&detail.Target.ID, &detail.Target.DisplayName, &detail.Target.Headline, &detail.Target.AvatarURL,
			&detail.Contact.ID, &detail.Contact.DisplayName, &detail.Contact.Headline, &detail.Contact.AvatarURL)
	if err != nil {
		return detail, mapError(err)
	}
	if err := json.Unmarshal(reasons, &detail.Reasons); err != nil {
		return detail, err
	}
	return detail, nil
}

// DecideIntro atomically approves or declines an intro. Approval creates the
// one allowed three-person chat, its system message and all notifications.
func (db *DB) DecideIntro(ctx context.Context, introID, actorID uuid.UUID, approve bool, reason, systemMessage string, now time.Time) (domain.DecideOutcome, error) {
	var outcome domain.DecideOutcome
	err := db.withTx(ctx, func(tx pgx.Tx) error {
		var intro domain.IntroRequest
		var targetID, requesterID uuid.UUID
		var requestText string
		err := tx.QueryRow(ctx, `
			SELECT ir.id, ir.request_id, ir.candidate_id, ir.mutual_contact_id, ir.status,
			       ir.message, ir.decline_reason, ir.created_at, ir.expires_at, ir.decided_at,
			       mc.target_id, r.requester_id, r.text
			FROM intro_requests ir
			JOIN match_candidates mc ON mc.id = ir.candidate_id
			JOIN requests r ON r.id = ir.request_id
			WHERE ir.id = $1 FOR UPDATE OF ir`, introID).
			Scan(&intro.ID, &intro.RequestID, &intro.CandidateID, &intro.MutualContactID,
				&intro.Status, &intro.Message, &intro.DeclineReason, &intro.CreatedAt,
				&intro.ExpiresAt, &intro.DecidedAt, &targetID, &requesterID, &requestText)
		if err != nil {
			return mapError(err)
		}
		if intro.MutualContactID != actorID {
			return domain.NewError(domain.CodeForbidden)
		}
		if intro.Status == domain.IntroApproved && approve {
			outcome.Intro = intro
			outcome.AlreadyDecided = true
			chat, err := db.chatForIntro(ctx, tx, intro.ID)
			if err != nil {
				return err
			}
			outcome.Chat = &chat
			return nil
		}
		if intro.Status != domain.IntroPending {
			if intro.Status == domain.IntroExpired {
				return domain.NewError(domain.CodeIntroExpired)
			}
			return domain.NewError(domain.CodeIntroDecided)
		}
		if !now.Before(intro.ExpiresAt) {
			if err := expireOne(ctx, tx, intro, requesterID, now); err != nil {
				return err
			}
			return domain.NewError(domain.CodeIntroExpired)
		}
		if approve {
			chat, err := approveOne(ctx, tx, intro, requesterID, targetID, requestText, systemMessage, now)
			if err != nil {
				return err
			}
			intro.Status = domain.IntroApproved
			intro.DecidedAt = &now
			outcome.Intro = intro
			outcome.Chat = &chat
			return nil
		}
		intro.Status = domain.IntroDeclined
		intro.DecidedAt = &now
		intro.DeclineReason = reason
		if _, err := tx.Exec(ctx, `UPDATE intro_requests SET status = 'DECLINED',
			decided_at = $2, decline_reason = $3 WHERE id = $1`,
			intro.ID, now, reason); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE requests SET status = 'INTRO_DECLINED', updated_at = $2
			WHERE id = $1`, intro.RequestID, now); err != nil {
			return err
		}
		if err := notify(ctx, tx, requesterID, domain.NotifyIntroDeclined, "intro_request",
			intro.ID, map[string]string{"intro_id": intro.ID.String()}, now); err != nil {
			return err
		}
		if err := appendAudit(ctx, tx, actorID, "intro.declined", "intro_request",
			intro.ID, map[string]string{"request_id": intro.RequestID.String()}, now); err != nil {
			return err
		}
		outcome.Intro = intro
		return nil
	})
	if err != nil {
		return outcome, err
	}
	return outcome, nil
}

func approveOne(ctx context.Context, tx pgx.Tx, intro domain.IntroRequest, requesterID, targetID uuid.UUID, requestText, systemMessage string, now time.Time) (domain.Chat, error) {
	chat := domain.Chat{
		ID: uuid.New(), IntroRequestID: intro.ID, Status: domain.ChatActive,
		CreatedAt: now, LastActivityAt: now,
	}
	if _, err := tx.Exec(ctx, `INSERT INTO chats
		(id, intro_request_id, status, created_at, last_activity_at)
		VALUES ($1,$2,'active',$3,$3)`, chat.ID, chat.IntroRequestID, now); err != nil {
		return chat, err
	}
	members := []struct {
		user uuid.UUID
		role domain.ChatMemberRole
	}{
		{requesterID, domain.RoleRequester},
		{targetID, domain.RoleTarget},
		{intro.MutualContactID, domain.RoleContact},
	}
	for _, member := range members {
		if _, err := tx.Exec(ctx, `INSERT INTO chat_members
			(chat_id, user_id, role, joined_at, last_read_at) VALUES ($1,$2,$3,$4,$4)`,
			chat.ID, member.user, member.role, now); err != nil {
			return chat, err
		}
	}
	if systemMessage == "" {
		systemMessage = "Ihr wurdet über einen gemeinsamen Kontakt miteinander bekannt gemacht. Anliegen: " + requestText
	}
	if _, err := tx.Exec(ctx, `INSERT INTO messages
		(id, chat_id, sender_id, type, body, created_at)
		VALUES ($1,$2,NULL,'system',$3,$4)`, uuid.New(), chat.ID, systemMessage, now); err != nil {
		return chat, err
	}
	if _, err := tx.Exec(ctx, `UPDATE intro_requests SET status = 'APPROVED', decided_at = $2
		WHERE id = $1`, intro.ID, now); err != nil {
		return chat, err
	}
	if _, err := tx.Exec(ctx, `UPDATE requests SET status = 'CHAT_ACTIVE', updated_at = $2
		WHERE id = $1`, intro.RequestID, now); err != nil {
		return chat, err
	}
	payload := map[string]string{
		"chat_id":  chat.ID.String(),
		"intro_id": intro.ID.String(),
	}
	if err := notify(ctx, tx, requesterID, domain.NotifyIntroApproved, "chat", chat.ID, payload, now); err != nil {
		return chat, err
	}
	if err := notify(ctx, tx, targetID, domain.NotifyChatStarted, "chat", chat.ID, payload, now); err != nil {
		return chat, err
	}
	if err := notify(ctx, tx, intro.MutualContactID, domain.NotifyChatStarted, "chat", chat.ID, payload, now); err != nil {
		return chat, err
	}
	if err := appendAudit(ctx, tx, intro.MutualContactID, "intro.approved", "intro_request",
		intro.ID, map[string]string{"request_id": intro.RequestID.String(), "chat_id": chat.ID.String()}, now); err != nil {
		return chat, err
	}
	return chat, nil
}

func expireOne(ctx context.Context, tx pgx.Tx, intro domain.IntroRequest, requesterID uuid.UUID, now time.Time) error {
	if _, err := tx.Exec(ctx, `UPDATE intro_requests SET status = 'EXPIRED', decided_at = $2
		WHERE id = $1 AND status = 'PENDING'`, intro.ID, now); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE requests SET status = 'EXPIRED', updated_at = $2
		WHERE id = $1 AND status = 'WAITING_FOR_INTRO'`, intro.RequestID, now); err != nil {
		return err
	}
	if err := notify(ctx, tx, requesterID, domain.NotifyIntroExpired, "intro_request",
		intro.ID, map[string]string{"intro_id": intro.ID.String()}, now); err != nil {
		return err
	}
	return appendAudit(ctx, tx, intro.MutualContactID, "intro.expired", "intro_request",
		intro.ID, map[string]string{"request_id": intro.RequestID.String()}, now)
}

func notify(ctx context.Context, tx pgx.Tx, userID uuid.UUID, ntype domain.NotificationType, entityType string, entityID uuid.UUID, payload map[string]string, now time.Time) error {
	return insertNotification(ctx, tx, domain.Notification{
		ID: uuid.New(), UserID: userID, Type: ntype, EntityType: entityType,
		EntityID: entityID, Payload: payload, CreatedAt: now,
	})
}

func appendAudit(ctx context.Context, tx pgx.Tx, actorID uuid.UUID, action, entityType string, entityID uuid.UUID, metadata map[string]string, now time.Time) error {
	payload, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO audit_events
		(id, actor_id, action, entity_type, entity_id, metadata, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		uuid.New(), actorID, action, entityType, entityID, payload, now)
	return err
}

func (db *DB) chatForIntro(ctx context.Context, tx pgx.Tx, introID uuid.UUID) (domain.Chat, error) {
	var chat domain.Chat
	err := tx.QueryRow(ctx, `SELECT id, intro_request_id, status, created_at, closed_at, last_activity_at
		FROM chats WHERE intro_request_id = $1`, introID).
		Scan(&chat.ID, &chat.IntroRequestID, &chat.Status, &chat.CreatedAt,
			&chat.ClosedAt, &chat.LastActivityAt)
	return chat, mapError(err)
}

// GetChatIDByIntro returns the chat created for an approved intro, if any.
func (db *DB) GetChatIDByIntro(ctx context.Context, introID uuid.UUID) (*uuid.UUID, error) {
	var id uuid.UUID
	err := db.pool.QueryRow(ctx,
		`SELECT id FROM chats WHERE intro_request_id = $1`, introID).Scan(&id)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, mapError(err)
	}
	return &id, nil
}

// ExpireIntros expires all pending intros whose 72-hour window has passed.
func (db *DB) ExpireIntros(ctx context.Context, now time.Time) ([]domain.IntroRequest, error) {
	var expired []domain.IntroRequest
	err := db.withTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `UPDATE intro_requests SET status = 'EXPIRED', decided_at = $1
			WHERE status = 'PENDING' AND expires_at <= $1
			RETURNING id, request_id, candidate_id, mutual_contact_id, status, message,
			          decline_reason, created_at, expires_at, decided_at`, now)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var intro domain.IntroRequest
			if err := rows.Scan(&intro.ID, &intro.RequestID, &intro.CandidateID,
				&intro.MutualContactID, &intro.Status, &intro.Message, &intro.DeclineReason,
				&intro.CreatedAt, &intro.ExpiresAt, &intro.DecidedAt); err != nil {
				return err
			}
			expired = append(expired, intro)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		for _, intro := range expired {
			var requesterID uuid.UUID
			if err := tx.QueryRow(ctx, `UPDATE requests SET status = 'EXPIRED', updated_at = $2
				WHERE id = $1 AND status = 'WAITING_FOR_INTRO' RETURNING requester_id`,
				intro.RequestID, now).Scan(&requesterID); err != nil {
				if err == pgx.ErrNoRows {
					continue
				}
				return err
			}
			if err := notify(ctx, tx, requesterID, domain.NotifyIntroExpired, "intro_request",
				intro.ID, map[string]string{"intro_id": intro.ID.String()}, now); err != nil {
				return err
			}
			if err := appendAudit(ctx, tx, intro.MutualContactID, "intro.expired",
				"intro_request", intro.ID, map[string]string{"request_id": intro.RequestID.String()}, now); err != nil {
				return err
			}
		}
		return nil
	})
	return expired, mapError(err)
}
