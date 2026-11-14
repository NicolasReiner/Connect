// Package chat implements the three-person warm-intro conversation, message
// pagination, leaving and inactivity completion.
package chat

import (
	"context"
	"encoding/base64"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

// Store is the persistence contract for chats.
type Store interface {
	ListChats(ctx context.Context, userID uuid.UUID, limit int, before *time.Time) ([]domain.ChatListItem, error)
	GetChatDetail(ctx context.Context, chatID, userID uuid.UUID, now time.Time) (domain.ChatDetail, error)
	ListMessages(ctx context.Context, chatID, userID uuid.UUID, before *time.Time, beforeID *uuid.UUID, limit int) ([]domain.Message, error)
	SendMessage(ctx context.Context, chatID, userID uuid.UUID, body string, messageType domain.MessageType, now time.Time) (domain.Message, error)
	LeaveChat(ctx context.Context, chatID, userID uuid.UUID, now time.Time) error
	CompleteInactiveChats(ctx context.Context, cutoff, now time.Time) (int, error)
	CountRecentMessages(ctx context.Context, chatID, userID uuid.UUID, since time.Time) (int, error)
	AppendAudit(ctx context.Context, event domain.AuditEvent) error
}

// Settings are chat-relevant config values.
type Settings struct {
	MaxMessageLength  int
	MessagesPerMinute int
	AutoCompleteAfter time.Duration
}

// Service implements chat use cases.
type Service struct {
	store    Store
	settings Settings
	now      func() time.Time
	newID    func() uuid.UUID
}

// NewService wires a chat service.
func NewService(store Store, settings Settings) *Service {
	return &Service{store: store, settings: settings, now: time.Now, newID: uuid.New}
}

// List returns the caller's chat list.
func (s *Service) List(ctx context.Context, userID uuid.UUID, limit int) ([]domain.ChatListItem, error) {
	if limit < 1 || limit > 100 {
		limit = 30
	}
	return s.store.ListChats(ctx, userID, limit, nil)
}

// Get returns metadata and marks messages as read.
func (s *Service) Get(ctx context.Context, userID, chatID uuid.UUID) (domain.ChatDetail, error) {
	return s.store.GetChatDetail(ctx, chatID, userID, s.now().UTC())
}

// Messages returns a page and the cursor for the next older page.
func (s *Service) Messages(ctx context.Context, userID, chatID uuid.UUID, cursor string, limit int) ([]domain.Message, string, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	var before *time.Time
	var beforeID *uuid.UUID
	if cursor != "" {
		t, id, err := decodeCursor(cursor)
		if err != nil {
			return nil, "", domain.NewError(domain.CodeValidation)
		}
		before, beforeID = &t, &id
	}
	messages, err := s.store.ListMessages(ctx, chatID, userID, before, beforeID, limit)
	if err != nil {
		return nil, "", err
	}
	next := cursor
	if len(messages) > 0 {
		next = encodeCursor(messages[0].CreatedAt, messages[0].ID)
	}
	return messages, next, nil
}

// Send validates and stores a message after membership and quota checks.
func (s *Service) Send(ctx context.Context, userID, chatID uuid.UUID, body string) (domain.Message, error) {
	body = strings.TrimSpace(body)
	length := utf8.RuneCountInString(body)
	if length < 1 || length > s.settings.MaxMessageLength {
		return domain.Message{}, domain.NewError(domain.CodeValidation)
	}
	for _, r := range body {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return domain.Message{}, domain.NewError(domain.CodeValidation)
		}
	}
	now := s.now().UTC()
	recent, err := s.store.CountRecentMessages(ctx, chatID, userID, now.Add(-time.Minute))
	if err != nil {
		return domain.Message{}, err
	}
	if recent >= s.settings.MessagesPerMinute {
		return domain.Message{}, domain.NewError(domain.CodeRateLimited)
	}
	message, err := s.store.SendMessage(ctx, chatID, userID, body, domain.MessageText, now)
	if err != nil {
		return domain.Message{}, err
	}
	_ = s.store.AppendAudit(ctx, domain.AuditEvent{
		ID: s.newID(), ActorID: &userID, Action: "chat.message_sent", EntityType: "chat",
		EntityID: chatID, CreatedAt: now, Metadata: map[string]string{},
	})
	return message, nil
}

// Leave removes the caller from the chat; a target leaving closes the request.
func (s *Service) Leave(ctx context.Context, userID, chatID uuid.UUID) error {
	return s.store.LeaveChat(ctx, chatID, userID, s.now().UTC())
}

// CompleteInactive is called by the worker.
func (s *Service) CompleteInactive(ctx context.Context) (int, error) {
	now := s.now().UTC()
	return s.store.CompleteInactiveChats(ctx, now.Add(-s.settings.AutoCompleteAfter), now)
}

func encodeCursor(t time.Time, id uuid.UUID) string {
	return base64.RawURLEncoding.EncodeToString(
		[]byte(t.UTC().Format(time.RFC3339Nano) + "|" + id.String()))
}

func decodeCursor(cursor string) (time.Time, uuid.UUID, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	parts := strings.SplitN(string(decoded), "|", 2)
	if len(parts) != 2 {
		return time.Time{}, uuid.Nil, domain.NewError(domain.CodeValidation)
	}
	t, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	id, err := uuid.Parse(parts[1])
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	return t, id, nil
}
