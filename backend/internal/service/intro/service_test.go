package intro

import (
	"context"
	"testing"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

type fakeStore struct {
	listInbox func(uuid.UUID, string, int, *time.Time) ([]domain.IntroInboxItem, error)
	detail    func(uuid.UUID) (domain.IntroDetail, error)
	decide    func(uuid.UUID, uuid.UUID, bool, string, string, time.Time) (domain.DecideOutcome, error)
	expire    func(time.Time) ([]domain.IntroRequest, error)
	chatID    func(uuid.UUID) (*uuid.UUID, error)
}

func (f *fakeStore) ListIntroInbox(_ context.Context, id uuid.UUID, status string, limit int, before *time.Time) ([]domain.IntroInboxItem, error) {
	if f.listInbox != nil {
		return f.listInbox(id, status, limit, before)
	}
	return nil, nil
}
func (f *fakeStore) GetIntroDetail(_ context.Context, id uuid.UUID) (domain.IntroDetail, error) {
	if f.detail != nil {
		return f.detail(id)
	}
	return domain.IntroDetail{}, domain.NewError(domain.CodeNotFound)
}
func (f *fakeStore) DecideIntro(_ context.Context, introID, actorID uuid.UUID, approve bool, reason, message string, now time.Time) (domain.DecideOutcome, error) {
	if f.decide != nil {
		return f.decide(introID, actorID, approve, reason, message, now)
	}
	return domain.DecideOutcome{}, nil
}
func (f *fakeStore) ExpireIntros(_ context.Context, now time.Time) ([]domain.IntroRequest, error) {
	if f.expire != nil {
		return f.expire(now)
	}
	return nil, nil
}
func (f *fakeStore) GetChatIDByIntro(_ context.Context, id uuid.UUID) (*uuid.UUID, error) {
	if f.chatID != nil {
		return f.chatID(id)
	}
	return nil, nil
}

func newTestService(store Store) *Service {
	service := NewService(store, Settings{SystemMessageTemplate: "Intro: {{request_text}}"})
	service.now = func() time.Time { return time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC) }
	return service
}

func introDetail(contact, requester uuid.UUID, status domain.IntroStatus) domain.IntroDetail {
	return domain.IntroDetail{
		Intro:     domain.IntroRequest{ID: uuid.New(), MutualContactID: contact, Status: status},
		Request:   domain.Request{ID: uuid.New(), RequesterID: requester, Text: "UI-Design Feedback"},
		Requester: domain.UserSummary{ID: requester, DisplayName: "Alex"},
		Target:    domain.UserSummary{DisplayName: "Sam"},
		Contact:   domain.UserSummary{ID: contact, DisplayName: "Mia"},
	}
}

func TestInboxValidatesStatusAndNormalizesLimit(t *testing.T) {
	var gotStatus string
	var gotLimit int
	store := &fakeStore{listInbox: func(_ uuid.UUID, status string, limit int, _ *time.Time) ([]domain.IntroInboxItem, error) {
		gotStatus, gotLimit = status, limit
		return nil, nil
	}}
	service := newTestService(store)
	if _, err := service.Inbox(context.Background(), uuid.New(), "pending", 0, nil); err != nil {
		t.Fatalf("Inbox() error = %v", err)
	}
	if gotStatus != "PENDING" || gotLimit != 30 {
		t.Errorf("status=%q limit=%d, want PENDING/30", gotStatus, gotLimit)
	}
	if _, err := service.Inbox(context.Background(), uuid.New(), "unknown", 10, nil); domain.CodeOf(err) != domain.CodeValidation {
		t.Fatalf("Inbox(unknown) error = %v, want VALIDATION", err)
	}
	if _, err := service.Inbox(context.Background(), uuid.New(), "approved", 500, nil); err != nil {
		t.Fatalf("Inbox(approved) error = %v", err)
	}
	if gotLimit != 30 {
		t.Errorf("limit = %d, want clamped to 30 for non-positive/oversized", gotLimit)
	}
}

func TestGetAuthorizesContactAndRequester(t *testing.T) {
	contact, requester, stranger := uuid.New(), uuid.New(), uuid.New()
	store := &fakeStore{detail: func(uuid.UUID) (domain.IntroDetail, error) {
		return introDetail(contact, requester, domain.IntroPending), nil
	}}
	service := newTestService(store)

	if _, isContact, err := service.Get(context.Background(), contact, uuid.New()); err != nil || !isContact {
		t.Fatalf("contact Get() = isContact=%v err=%v", isContact, err)
	}
	if _, isContact, err := service.Get(context.Background(), requester, uuid.New()); err != nil || isContact {
		t.Fatalf("requester Get() = isContact=%v err=%v", isContact, err)
	}
	if _, _, err := service.Get(context.Background(), stranger, uuid.New()); domain.CodeOf(err) != domain.CodeForbidden {
		t.Fatalf("stranger Get() error = %v, want FORBIDDEN", err)
	}
}

func TestDecideOnlyAllowsDesignatedContact(t *testing.T) {
	contact, requester := uuid.New(), uuid.New()
	store := &fakeStore{detail: func(uuid.UUID) (domain.IntroDetail, error) {
		return introDetail(contact, requester, domain.IntroPending), nil
	}}
	service := newTestService(store)
	if _, err := service.Decide(context.Background(), requester, uuid.New(), true, ""); domain.CodeOf(err) != domain.CodeForbidden {
		t.Fatalf("Decide(requester) error = %v, want FORBIDDEN", err)
	}
}

func TestDecideExpandsTemplateAndPassesReason(t *testing.T) {
	contact, requester := uuid.New(), uuid.New()
	var gotMessage, gotReason string
	var gotApprove bool
	store := &fakeStore{
		detail: func(uuid.UUID) (domain.IntroDetail, error) {
			return introDetail(contact, requester, domain.IntroPending), nil
		},
		decide: func(_ uuid.UUID, actor uuid.UUID, approve bool, reason, message string, _ time.Time) (domain.DecideOutcome, error) {
			if actor != contact {
				t.Errorf("actor = %s, want contact", actor)
			}
			gotMessage, gotReason, gotApprove = message, reason, approve
			return domain.DecideOutcome{Intro: domain.IntroRequest{Status: domain.IntroApproved}}, nil
		},
	}
	service := newTestService(store)
	outcome, err := service.Decide(context.Background(), contact, uuid.New(), true, "  gerne  ")
	if err != nil {
		t.Fatalf("Decide() error = %v", err)
	}
	if outcome.Intro.Status != domain.IntroApproved {
		t.Errorf("status = %s, want APPROVED", outcome.Intro.Status)
	}
	if gotMessage != "Intro: UI-Design Feedback" || gotReason != "gerne" || !gotApprove {
		t.Errorf("message=%q reason=%q approve=%v", gotMessage, gotReason, gotApprove)
	}
}

func TestDecideRejectsOverlongReason(t *testing.T) {
	contact, requester := uuid.New(), uuid.New()
	store := &fakeStore{detail: func(uuid.UUID) (domain.IntroDetail, error) {
		return introDetail(contact, requester, domain.IntroPending), nil
	}}
	service := newTestService(store)
	long := make([]rune, 501)
	for i := range long {
		long[i] = 'a'
	}
	if _, err := service.Decide(context.Background(), contact, uuid.New(), false, string(long)); domain.CodeOf(err) != domain.CodeValidation {
		t.Fatalf("Decide(overlong) error = %v, want VALIDATION", err)
	}
}

func TestExpireAllReturnsCount(t *testing.T) {
	store := &fakeStore{expire: func(time.Time) ([]domain.IntroRequest, error) {
		return []domain.IntroRequest{{}, {}}, nil
	}}
	service := newTestService(store)
	count, err := service.ExpireAll(context.Background())
	if err != nil || count != 2 {
		t.Fatalf("ExpireAll() = %d, %v, want 2, nil", count, err)
	}
}
