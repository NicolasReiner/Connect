package postgres

import (
	"context"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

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
