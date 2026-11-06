package chat

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

type fakeStore struct {
	chats    func(uuid.UUID, int, *time.Time) ([]domain.ChatListItem, error)
	detail   func(uuid.UUID, uuid.UUID, time.Time) (domain.ChatDetail, error)
	messages func(uuid.UUID, uuid.UUID, *time.Time, *uuid.UUID, int) ([]domain.Message, error)
	send     func(uuid.UUID, uuid.UUID, string, domain.MessageType, time.Time) (domain.Message, error)
	leave    func(uuid.UUID, uuid.UUID, time.Time) error
	complete func(time.Time, time.Time) (int, error)
	recent   func(uuid.UUID, uuid.UUID, time.Time) (int, error)
	audit    []domain.AuditEvent
}

func (f *fakeStore) ListChats(_ context.Context, id uuid.UUID, limit int, before *time.Time) ([]domain.ChatListItem, error) {
	if f.chats != nil {
		return f.chats(id, limit, before)
	}
	return nil, nil
}
func (f *fakeStore) GetChatDetail(_ context.Context, chatID, userID uuid.UUID, now time.Time) (domain.ChatDetail, error) {
	if f.detail != nil {
		return f.detail(chatID, userID, now)
	}
	return domain.ChatDetail{}, nil
}
func (f *fakeStore) ListMessages(_ context.Context, chatID, userID uuid.UUID, before *time.Time, beforeID *uuid.UUID, limit int) ([]domain.Message, error) {
	if f.messages != nil {
		return f.messages(chatID, userID, before, beforeID, limit)
	}
	return nil, nil
}
func (f *fakeStore) SendMessage(_ context.Context, chatID, userID uuid.UUID, body string, messageType domain.MessageType, now time.Time) (domain.Message, error) {
	if f.send != nil {
		return f.send(chatID, userID, body, messageType, now)
	}
	return domain.Message{}, nil
}
func (f *fakeStore) LeaveChat(_ context.Context, chatID, userID uuid.UUID, now time.Time) error {
	if f.leave != nil {
		return f.leave(chatID, userID, now)
	}
	return nil
}
func (f *fakeStore) CompleteInactiveChats(_ context.Context, cutoff, now time.Time) (int, error) {
	if f.complete != nil {
		return f.complete(cutoff, now)
	}
	return 0, nil
}
func (f *fakeStore) CountRecentMessages(_ context.Context, chatID, userID uuid.UUID, since time.Time) (int, error) {
	if f.recent != nil {
		return f.recent(chatID, userID, since)
	}
	return 0, nil
}
func (f *fakeStore) AppendAudit(_ context.Context, event domain.AuditEvent) error {
	f.audit = append(f.audit, event)
	return nil
}

func newTestService(store Store) *Service {
	service := NewService(store, Settings{
		MaxMessageLength: 4000, MessagesPerMinute: 30,
		AutoCompleteAfter: 14 * 24 * time.Hour,
	})
	service.now = func() time.Time { return time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC) }
	return service
}

func TestListNormalizesLimit(t *testing.T) {
	var got int
	store := &fakeStore{chats: func(_ uuid.UUID, limit int, _ *time.Time) ([]domain.ChatListItem, error) {
		got = limit
		return nil, nil
	}}
	service := newTestService(store)
	_, _ = service.List(context.Background(), uuid.New(), 0)
	if got != 30 {
		t.Errorf("limit = %d, want 30", got)
	}
	_, _ = service.List(context.Background(), uuid.New(), 500)
	if got != 30 {
		t.Errorf("limit = %d, want 30", got)
	}
}

func TestMessagesRejectsInvalidCursor(t *testing.T) {
	service := newTestService(&fakeStore{})
	if _, _, err := service.Messages(context.Background(), uuid.New(), uuid.New(), "not-base64", 50); domain.CodeOf(err) != domain.CodeValidation {
		t.Fatalf("Messages() error = %v, want VALIDATION", err)
	}
}

func TestMessagesReturnsNextCursor(t *testing.T) {
	message := domain.Message{
		ID: uuid.New(), Body: "Hallo", Type: domain.MessageText,
		CreatedAt: time.Date(2026, 11, 6, 11, 0, 0, 0, time.UTC),
	}
	store := &fakeStore{messages: func(_ uuid.UUID, _ uuid.UUID, _ *time.Time, _ *uuid.UUID, _ int) ([]domain.Message, error) {
		return []domain.Message{message}, nil
	}}
	service := newTestService(store)
	messages, cursor, err := service.Messages(context.Background(), uuid.New(), uuid.New(), "", 50)
	if err != nil {
		t.Fatalf("Messages() error = %v", err)
	}
	if len(messages) != 1 || cursor == "" {
		t.Fatalf("messages=%v cursor=%q", messages, cursor)
	}
	decodedTime, decodedID, err := decodeCursor(cursor)
	if err != nil || decodedID != message.ID || !decodedTime.Equal(message.CreatedAt) {
		t.Errorf("decodeCursor() = %s %s %v", decodedTime, decodedID, err)
	}
}

func TestSendValidatesBody(t *testing.T) {
	service := newTestService(&fakeStore{})
	for _, body := range []string{"", "   ", string(make([]byte, 4001)), "bad\x00body"} {
		if _, err := service.Send(context.Background(), uuid.New(), uuid.New(), body); domain.CodeOf(err) != domain.CodeValidation {
			t.Errorf("Send(%q) error = %v, want VALIDATION", body, err)
		}
	}
}

func TestSendEnforcesPerMinuteQuota(t *testing.T) {
	store := &fakeStore{recent: func(uuid.UUID, uuid.UUID, time.Time) (int, error) { return 30, nil }}
	service := newTestService(store)
	if _, err := service.Send(context.Background(), uuid.New(), uuid.New(), "Hallo"); domain.CodeOf(err) != domain.CodeRateLimited {
		t.Fatalf("Send() error = %v, want RATE_LIMITED", err)
	}
}

func TestSendStoresTrimmedMessageAndAudits(t *testing.T) {
	chatID, userID := uuid.New(), uuid.New()
	store := &fakeStore{
		recent: func(uuid.UUID, uuid.UUID, time.Time) (int, error) { return 2, nil },
		send: func(gotChat, gotUser uuid.UUID, body string, messageType domain.MessageType, _ time.Time) (domain.Message, error) {
			if gotChat != chatID || gotUser != userID || body != "Hallo" || messageType != domain.MessageText {
				t.Errorf("unexpected send args: %s %s %q %s", gotChat, gotUser, body, messageType)
			}
			return domain.Message{ID: uuid.New(), ChatID: chatID, Body: body, Type: messageType}, nil
		},
	}
	service := newTestService(store)
	if _, err := service.Send(context.Background(), userID, chatID, "  Hallo  "); err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if len(store.audit) != 1 || store.audit[0].Action != "chat.message_sent" {
		t.Errorf("audit = %+v, want one message audit", store.audit)
	}
}

func TestLeaveAndCompleteInactiveDelegate(t *testing.T) {
	chatID, userID := uuid.New(), uuid.New()
	left, completed := false, false
	store := &fakeStore{
		leave: func(gotChat, gotUser uuid.UUID, _ time.Time) error {
			left = gotChat == chatID && gotUser == userID
			return nil
		},
		complete: func(cutoff, now time.Time) (int, error) {
			completed = true
			if now.Sub(cutoff) != 14*24*time.Hour {
				t.Errorf("cutoff delta = %s, want 14 days", now.Sub(cutoff))
			}
			return 3, nil
		},
	}
	service := newTestService(store)
	if err := service.Leave(context.Background(), userID, chatID); err != nil || !left {
		t.Fatalf("Leave() = %v, left=%v", err, left)
	}
	count, err := service.CompleteInactive(context.Background())
	if err != nil || count != 3 || !completed {
		t.Fatalf("CompleteInactive() = %d, %v, completed=%v", count, err, completed)
	}
}

func TestCursorRoundTripRejectsMalformedPayload(t *testing.T) {
	if _, _, err := decodeCursor(encodeCursor(time.Now(), uuid.New())); err != nil {
		t.Fatalf("round trip error = %v", err)
	}
	bad := []string{
		encodeRaw("no-separator"),
		encodeRaw("not-a-time|" + uuid.NewString()),
		encodeRaw(time.Now().Format(time.RFC3339Nano) + "|not-a-uuid"),
	}
	for _, cursor := range bad {
		if _, _, err := decodeCursor(cursor); err == nil {
			t.Errorf("decodeCursor(%q) error = nil, want error", cursor)
		}
	}
}

func encodeRaw(value string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(value))
}

func TestMessageLengthIsRuneBased(t *testing.T) {
	store := &fakeStore{send: func(_ uuid.UUID, _ uuid.UUID, body string, _ domain.MessageType, _ time.Time) (domain.Message, error) {
		return domain.Message{Body: body}, nil
	}}
	service := NewService(store, Settings{MaxMessageLength: 5, MessagesPerMinute: 30, AutoCompleteAfter: time.Hour})
	service.now = func() time.Time { return time.Now().UTC() }
	if _, err := service.Send(context.Background(), uuid.New(), uuid.New(), strings.Repeat("ä", 5)); err != nil {
		t.Fatalf("Send(5 runes) error = %v", err)
	}
	if _, err := service.Send(context.Background(), uuid.New(), uuid.New(), strings.Repeat("ä", 6)); domain.CodeOf(err) != domain.CodeValidation {
		t.Errorf("Send(6 runes) error = %v, want VALIDATION", err)
	}
}
