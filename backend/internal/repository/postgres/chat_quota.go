package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// CountRecentMessages powers the per-chat anti-spam quota.
func (db *DB) CountRecentMessages(ctx context.Context, chatID, userID uuid.UUID, since time.Time) (int, error) {
	var count int
	err := db.pool.QueryRow(ctx, `SELECT count(*) FROM messages
		WHERE chat_id = $1 AND sender_id = $2 AND created_at >= $3`,
		chatID, userID, since).Scan(&count)
	return count, mapError(err)
}
