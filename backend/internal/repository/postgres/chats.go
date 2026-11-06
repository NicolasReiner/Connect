package postgres

import (
	"context"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ListChats returns all chats the user has not left, newest activity first.
func (db *DB) ListChats(ctx context.Context, userID uuid.UUID, limit int, before *time.Time) ([]domain.ChatListItem, error) {
	query := `
		SELECT c.id, c.status, r.text, COALESCE(last.body, ''), c.last_activity_at,
		       (SELECT count(*) FROM messages m
		        WHERE m.chat_id = c.id AND m.created_at > cm.last_read_at
		          AND (m.sender_id IS NULL OR m.sender_id <> $1)) AS unread
		FROM chats c
		JOIN chat_members cm ON cm.chat_id = c.id AND cm.user_id = $1 AND cm.left_at IS NULL
		JOIN intro_requests ir ON ir.id = c.intro_request_id
		JOIN requests r ON r.id = ir.request_id
		LEFT JOIN LATERAL (SELECT body FROM messages
		                   WHERE chat_id = c.id ORDER BY created_at DESC, id DESC LIMIT 1) last ON true
		WHERE ($3::timestamptz IS NULL OR c.last_activity_at < $3)
		ORDER BY c.last_activity_at DESC LIMIT $2`
	var beforeArg any
	if before != nil {
		beforeArg = *before
	}
	rows, err := db.pool.Query(ctx, query, userID, limit, beforeArg)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var items []domain.ChatListItem
	byID := make(map[uuid.UUID]int)
	for rows.Next() {
		var item domain.ChatListItem
		if err := rows.Scan(&item.ID, &item.Status, &item.RequestText, &item.LastMessage,
			&item.LastActivityAt, &item.Unread); err != nil {
			return nil, mapError(err)
		}
		byID[item.ID] = len(items)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err)
	}
	if len(items) == 0 {
		return items, nil
	}
	ids := make([]uuid.UUID, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	participants, err := db.loadParticipants(ctx, ids)
	if err != nil {
		return nil, err
	}
	for chatID, list := range participants {
		if idx, ok := byID[chatID]; ok {
			items[idx].Participants = list
		}
	}
	return items, nil
}

func (db *DB) loadParticipants(ctx context.Context, chatIDs []uuid.UUID) (map[uuid.UUID][]domain.ChatParticipant, error) {
	rows, err := db.pool.Query(ctx, `
		SELECT cm.chat_id, u.id, u.display_name, COALESCE(p.headline, ''),
		       COALESCE(p.avatar_url, ''), cm.role, cm.left_at
		FROM chat_members cm
		JOIN users u ON u.id = cm.user_id
		LEFT JOIN profiles p ON p.user_id = u.id
		WHERE cm.chat_id = ANY($1) ORDER BY cm.joined_at`, chatIDs)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	result := make(map[uuid.UUID][]domain.ChatParticipant)
	for rows.Next() {
		var chatID uuid.UUID
		var p domain.ChatParticipant
		if err := rows.Scan(&chatID, &p.UserID, &p.DisplayName, &p.Headline,
			&p.AvatarURL, &p.Role, &p.LeftAt); err != nil {
			return nil, mapError(err)
		}
		result[chatID] = append(result[chatID], p)
	}
	return result, mapError(rows.Err())
}

// GetChatDetail authorizes membership, marks the chat read and returns metadata.
func (db *DB) GetChatDetail(ctx context.Context, chatID, userID uuid.UUID, now time.Time) (domain.ChatDetail, error) {
	var detail domain.ChatDetail
	var requestText string
	err := db.pool.QueryRow(ctx, `
		SELECT c.id, c.intro_request_id, c.status, c.created_at, c.closed_at, c.last_activity_at, r.text
		FROM chats c
		JOIN chat_members cm ON cm.chat_id = c.id AND cm.user_id = $2 AND cm.left_at IS NULL
		JOIN intro_requests ir ON ir.id = c.intro_request_id
		JOIN requests r ON r.id = ir.request_id
		WHERE c.id = $1`, chatID, userID).
		Scan(&detail.Chat.ID, &detail.Chat.IntroRequestID, &detail.Chat.Status,
			&detail.Chat.CreatedAt, &detail.Chat.ClosedAt, &detail.Chat.LastActivityAt, &requestText)
	if err != nil {
		return detail, db.chatError(ctx, chatID, userID, err)
	}
	detail.RequestText = requestText
	participants, err := db.loadParticipants(ctx, []uuid.UUID{chatID})
	if err != nil {
		return detail, err
	}
	detail.Participants = participants[chatID]
	if _, err := db.pool.Exec(ctx, `UPDATE chat_members SET last_read_at = $3
		WHERE chat_id = $1 AND user_id = $2`, chatID, userID, now); err != nil {
		return detail, mapError(err)
	}
	return detail, nil
}

// ListMessages returns a page of messages in ascending order together with the
// cursor for the next (older) page.
func (db *DB) ListMessages(ctx context.Context, chatID, userID uuid.UUID, before *time.Time, beforeID *uuid.UUID, limit int) ([]domain.Message, error) {
	if err := db.requireMember(ctx, chatID, userID); err != nil {
		return nil, err
	}
	query := `SELECT id, chat_id, sender_id, type, body, created_at FROM messages
		WHERE chat_id = $1`
	args := []any{chatID, limit}
	if before != nil && beforeID != nil {
		query += ` AND (created_at, id) < ($3, $4)`
		args = append(args, *before, *beforeID)
	}
	query += ` ORDER BY created_at DESC, id DESC LIMIT $2`
	rows, err := db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var messages []domain.Message
	for rows.Next() {
		var m domain.Message
		if err := rows.Scan(&m.ID, &m.ChatID, &m.SenderID, &m.Type, &m.Body, &m.CreatedAt); err != nil {
			return nil, mapError(err)
		}
		messages = append(messages, m)
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err)
	}
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}
	return messages, nil
}

// SendMessage stores a message only for an active member of an active chat.
func (db *DB) SendMessage(ctx context.Context, chatID, userID uuid.UUID, body string, messageType domain.MessageType, now time.Time) (domain.Message, error) {
	var message domain.Message
	err := db.pool.QueryRow(ctx, `
		WITH valid AS (
			SELECT 1 FROM chats c
			JOIN chat_members cm ON cm.chat_id = c.id
			WHERE c.id = $1 AND cm.user_id = $2 AND cm.left_at IS NULL AND c.status = 'active'
		), inserted AS (
			INSERT INTO messages (id, chat_id, sender_id, type, body, created_at)
			SELECT $3, $1, $2, $4, $5, $6 FROM valid
			RETURNING id, chat_id, sender_id, type, body, created_at
		)
		SELECT id, chat_id, sender_id, type, body, created_at FROM inserted`,
		chatID, userID, uuid.New(), messageType, body, now).
		Scan(&message.ID, &message.ChatID, &message.SenderID, &message.Type,
			&message.Body, &message.CreatedAt)
	if err != nil {
		return message, db.chatError(ctx, chatID, userID, err)
	}
	_, err = db.pool.Exec(ctx, `UPDATE chats SET last_activity_at = $2 WHERE id = $1`, chatID, now)
	return message, mapError(err)
}

// LeaveChat marks the member as left. If the target leaves, the chat and
// request are closed and the other participants are notified.
func (db *DB) LeaveChat(ctx context.Context, chatID, userID uuid.UUID, now time.Time) error {
	return mapError(db.withTx(ctx, func(tx pgx.Tx) error {
		var role domain.ChatMemberRole
		var chatStatus domain.ChatStatus
		err := tx.QueryRow(ctx, `SELECT cm.role, c.status FROM chat_members cm
			JOIN chats c ON c.id = cm.chat_id
			WHERE cm.chat_id = $1 AND cm.user_id = $2 AND cm.left_at IS NULL FOR UPDATE OF cm`,
			chatID, userID).Scan(&role, &chatStatus)
		if err != nil {
			return db.chatError(ctx, chatID, userID, err)
		}
		if _, err := tx.Exec(ctx, `UPDATE chat_members SET left_at = $3
			WHERE chat_id = $1 AND user_id = $2`, chatID, userID, now); err != nil {
			return err
		}
		if role != domain.RoleTarget || chatStatus != domain.ChatActive {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE chats SET status = 'closed', closed_at = $2
			WHERE id = $1`, chatID, now); err != nil {
			return err
		}
		var requestID uuid.UUID
		var requesterID uuid.UUID
		lookupErr := tx.QueryRow(ctx, `UPDATE requests r SET status = 'CLOSED_BY_TARGET', updated_at = $2
			FROM intro_requests ir WHERE ir.request_id = r.id AND ir.id =
			  (SELECT intro_request_id FROM chats WHERE id = $1)
			AND r.status = 'CHAT_ACTIVE' RETURNING r.id, r.requester_id`,
			chatID, now).Scan(&requestID, &requesterID)
		if lookupErr != nil && lookupErr != pgx.ErrNoRows {
			return lookupErr
		}
		if lookupErr == nil {
			if err := notify(ctx, tx, requesterID, domain.NotifyChatClosed, "chat", chatID,
				map[string]string{"chat_id": chatID.String(), "reason": "target_left"}, now); err != nil {
				return err
			}
		}
		return appendAudit(ctx, tx, userID, "chat.target_left", "chat", chatID,
			map[string]string{"request_id": requestID.String()}, now)
	}))
}

// CompleteInactiveChats auto-completes chats without activity before cutoff.
func (db *DB) CompleteInactiveChats(ctx context.Context, cutoff, now time.Time) (int, error) {
	var count int
	err := db.withTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `UPDATE chats SET status = 'completed', closed_at = $2
			WHERE status = 'active' AND last_activity_at < $1 RETURNING id`, cutoff, now)
		if err != nil {
			return err
		}
		defer rows.Close()
		var chatIDs []uuid.UUID
		for rows.Next() {
			var id uuid.UUID
			if err := rows.Scan(&id); err != nil {
				return err
			}
			chatIDs = append(chatIDs, id)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		count = len(chatIDs)
		for _, chatID := range chatIDs {
			_, err := tx.Exec(ctx, `UPDATE requests r SET status = 'COMPLETED', updated_at = $2,
				completed_at = $2 FROM intro_requests ir, chats c
				WHERE c.id = $1 AND ir.id = c.intro_request_id AND ir.request_id = r.id
				  AND r.status = 'CHAT_ACTIVE'`, chatID, now)
			if err != nil {
				return err
			}
		}
		return nil
	})
	return count, mapError(err)
}

func (db *DB) requireMember(ctx context.Context, chatID, userID uuid.UUID) error {
	var exists bool
	err := db.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM chat_members
		WHERE chat_id = $1 AND user_id = $2 AND left_at IS NULL)`, chatID, userID).Scan(&exists)
	if err != nil {
		return mapError(err)
	}
	if !exists {
		return domain.NewError(domain.CodeForbidden)
	}
	return nil
}

func (db *DB) chatError(ctx context.Context, chatID, userID uuid.UUID, cause error) error {
	if cause != pgx.ErrNoRows {
		return mapError(cause)
	}
	var exists bool
	if err := db.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM chats WHERE id = $1)`,
		chatID).Scan(&exists); err != nil {
		return mapError(err)
	}
	if !exists {
		return domain.NewError(domain.CodeNotFound)
	}
	if err := db.requireMember(ctx, chatID, userID); err != nil {
		return err
	}
	return domain.NewError(domain.CodeChatClosed)
}
