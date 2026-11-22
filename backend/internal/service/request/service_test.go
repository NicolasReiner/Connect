package request

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	servicematching "github.com/NicolasReiner/Connect/backend/internal/service/matching"
	"github.com/google/uuid"
)

type fakeStore struct {
	saveNew          func(domain.Request, *domain.MatchCandidate, *domain.IntroRequest, *domain.Notification) error
	saveRematch      func(domain.Request, domain.MatchCandidate, *domain.IntroRequest, domain.Notification) error
	updateAttempt    func(uuid.UUID, uuid.UUID, []domain.RequestStatus, domain.RequestStatus, int, *time.Time, time.Time) error
	getRequest       func(uuid.UUID) (domain.Request, error)
	listRequests     func(uuid.UUID, int, *time.Time) ([]domain.RequestListItem, error)
	countOpen        func(uuid.UUID) (int, error)
	countSince       func(uuid.UUID, time.Time) (int, error)
	latestCandidate  func(uuid.UUID) (*domain.MatchCandidate, error)
	introByCandidate func(uuid.UUID) (*domain.IntroRequest, error)
	chatByIntro      func(uuid.UUID) (*uuid.UUID, error)
	userSummary      func(uuid.UUID) (domain.UserSummary, error)
	cancel           func(uuid.UUID, uuid.UUID, time.Time) error
	complete         func(uuid.UUID, uuid.UUID, time.Time) error
	audit            []domain.AuditEvent
}

func (f *fakeStore) SaveNewRequest(_ context.Context, r domain.Request, c *domain.MatchCandidate, i *domain.IntroRequest, n *domain.Notification) error {
	if f.saveNew != nil {
		return f.saveNew(r, c, i, n)
	}
	return nil
}
func (f *fakeStore) SaveRematch(_ context.Context, r domain.Request, c domain.MatchCandidate, i *domain.IntroRequest, n domain.Notification) error {
	if f.saveRematch != nil {
		return f.saveRematch(r, c, i, n)
	}
	return nil
}
func (f *fakeStore) UpdateRequestAttempt(_ context.Context, id, requester uuid.UUID, from []domain.RequestStatus, to domain.RequestStatus, attempts int, expires *time.Time, now time.Time) error {
	if f.updateAttempt != nil {
		return f.updateAttempt(id, requester, from, to, attempts, expires, now)
	}
	return nil
}
func (f *fakeStore) GetRequest(_ context.Context, id uuid.UUID) (domain.Request, error) {
	if f.getRequest != nil {
		return f.getRequest(id)
	}
	return domain.Request{}, domain.NewError(domain.CodeNotFound)
}
func (f *fakeStore) ListRequests(_ context.Context, id uuid.UUID, limit int, before *time.Time) ([]domain.RequestListItem, error) {
	if f.listRequests != nil {
		return f.listRequests(id, limit, before)
	}
	return nil, nil
}
func (f *fakeStore) CountOpenRequests(_ context.Context, id uuid.UUID) (int, error) {
	if f.countOpen != nil {
		return f.countOpen(id)
	}
	return 0, nil
}
func (f *fakeStore) CountRequestsSince(_ context.Context, id uuid.UUID, since time.Time) (int, error) {
	if f.countSince != nil {
		return f.countSince(id, since)
	}
	return 0, nil
}
func (f *fakeStore) GetLatestCandidate(_ context.Context, id uuid.UUID) (*domain.MatchCandidate, error) {
	if f.latestCandidate != nil {
		return f.latestCandidate(id)
	}
	return nil, nil
}
func (f *fakeStore) GetIntroByCandidate(_ context.Context, id uuid.UUID) (*domain.IntroRequest, error) {
	if f.introByCandidate != nil {
		return f.introByCandidate(id)
	}
	return nil, nil
}
func (f *fakeStore) GetChatIDByIntro(_ context.Context, id uuid.UUID) (*uuid.UUID, error) {
	if f.chatByIntro != nil {
		return f.chatByIntro(id)
	}
	return nil, nil
}
func (f *fakeStore) GetUserSummary(_ context.Context, id uuid.UUID) (domain.UserSummary, error) {
	if f.userSummary != nil {
		return f.userSummary(id)
	}
	return domain.UserSummary{ID: id, DisplayName: "Person"}, nil
}
func (f *fakeStore) CancelRequest(_ context.Context, id, requester uuid.UUID, now time.Time) error {
	if f.cancel != nil {
		return f.cancel(id, requester, now)
	}
	return nil
}
func (f *fakeStore) CompleteRequest(_ context.Context, id, requester uuid.UUID, now time.Time) error {
	if f.complete != nil {
		return f.complete(id, requester, now)
	}
	return nil
}
func (f *fakeStore) AppendAudit(_ context.Context, event domain.AuditEvent) error {
	f.audit = append(f.audit, event)
	return nil
}

type fakeMatcher struct {
	result *domain.MatchResult
	err    error
	calls  int
}

func (m *fakeMatcher) Match(_ context.Context, _ servicematching.Input) (*domain.MatchResult, error) {
	m.calls++
	return m.result, m.err
}

type fakeConsent struct {
	allowed bool
	err     error
}

func (c *fakeConsent) HasRequiredConsents(context.Context, uuid.UUID, []domain.ConsentType, string) (bool, error) {
	return c.allowed, c.err
}

type fakeCommunity struct {
	member bool
	err    error
}

func (c *fakeCommunity) IsActiveMember(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return c.member, c.err
}

func newTestService(store Store, matcher Matcher, consent ConsentChecker, community CommunityChecker) *Service {
	service := NewService(store, matcher, consent, community, Settings{
		PolicyVersion: "2026-11-01", MaxLength: 280, OpenRequests: 3,
		RequestsPerDay: 5, MaxAttempts: 3, IntroExpiry: 72 * time.Hour,
	})
	service.now = func() time.Time { return time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC) }
	return service
}

func TestCreateValidatesText(t *testing.T) {
	service := newTestService(&fakeStore{}, &fakeMatcher{}, &fakeConsent{allowed: true}, &fakeCommunity{member: true})
	cases := []string{"", "   ", "https://example.com", "mail me at a@b.de", string(make([]byte, 281))}
	for _, text := range cases {
		if _, err := service.Create(context.Background(), uuid.New(), CreateInput{CommunityID: uuid.New(), Text: text}); domain.CodeOf(err) != domain.CodeValidation {
			t.Errorf("Create(%q) error = %v, want VALIDATION", text, err)
		}
	}
	long := strings.Repeat("ä", 281)
	if _, err := service.Create(context.Background(), uuid.New(), CreateInput{CommunityID: uuid.New(), Text: long}); domain.CodeOf(err) != domain.CodeValidation {
		t.Errorf("Create(281 runes) error = %v, want VALIDATION", err)
	}
	if _, err := service.Create(context.Background(), uuid.New(), CreateInput{CommunityID: uuid.New(), Text: "Hilfe bei UI-Design"}); err != nil {
		t.Errorf("Create(valid) error = %v", err)
	}
}

func TestCreateRequiresBothConsentsBeforeMatching(t *testing.T) {
	matcher := &fakeMatcher{}
	service := newTestService(&fakeStore{}, matcher, &fakeConsent{allowed: false}, &fakeCommunity{member: true})
	_, err := service.Create(context.Background(), uuid.New(), CreateInput{CommunityID: uuid.New(), Text: "Ich suche UI-Design Feedback."})
	if domain.CodeOf(err) != domain.CodeConsentRequired {
		t.Fatalf("Create() error = %v, want CONSENT_REQUIRED", err)
	}
	if matcher.calls != 0 {
		t.Errorf("matcher called %d times, want 0", matcher.calls)
	}
}

func TestCreateRejectsNonMember(t *testing.T) {
	service := newTestService(&fakeStore{}, &fakeMatcher{}, &fakeConsent{allowed: true}, &fakeCommunity{member: false})
	_, err := service.Create(context.Background(), uuid.New(), CreateInput{CommunityID: uuid.New(), Text: "Ich suche UI-Design Feedback."})
	if domain.CodeOf(err) != domain.CodeForbidden {
		t.Fatalf("Create() error = %v, want FORBIDDEN", err)
	}
}

func TestCreateEnforcesOpenAndDailyQuotas(t *testing.T) {
	cases := map[string]struct {
		open, daily int
	}{
		"open requests":  {open: 3, daily: 0},
		"daily requests": {open: 0, daily: 5},
	}
	for name, values := range cases {
		t.Run(name, func(t *testing.T) {
			store := &fakeStore{
				countOpen:  func(uuid.UUID) (int, error) { return values.open, nil },
				countSince: func(uuid.UUID, time.Time) (int, error) { return values.daily, nil },
			}
			service := newTestService(store, &fakeMatcher{}, &fakeConsent{allowed: true}, &fakeCommunity{member: true})
			_, err := service.Create(context.Background(), uuid.New(), CreateInput{CommunityID: uuid.New(), Text: "Ich suche UI-Design Feedback."})
			if domain.CodeOf(err) != domain.CodeQuotaExceeded {
				t.Fatalf("Create() error = %v, want QUOTA_EXCEEDED", err)
			}
		})
	}
}

func TestCreateWithoutMatchStoresNoMatch(t *testing.T) {
	var saved domain.Request
	store := &fakeStore{saveNew: func(r domain.Request, c *domain.MatchCandidate, i *domain.IntroRequest, n *domain.Notification) error {
		saved = r
		if c != nil || i != nil || n != nil {
			t.Error("matcher-less request stored candidate, intro or notification")
		}
		return nil
	}}
	service := newTestService(store, &fakeMatcher{}, &fakeConsent{allowed: true}, &fakeCommunity{member: true})
	detail, err := service.Create(context.Background(), uuid.New(), CreateInput{CommunityID: uuid.New(), Text: "Ich suche Kaffee."})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if detail.Request.Status != domain.RequestNoMatch || saved.Status != domain.RequestNoMatch {
		t.Errorf("status = %s, want NO_MATCH", detail.Request.Status)
	}
	if saved.Attempts != 1 || saved.ExpiresAt != nil {
		t.Errorf("unexpected request: %+v", saved)
	}
	if len(store.audit) != 1 || store.audit[0].Action != "request.created" {
		t.Errorf("audit = %+v, want one request.created event", store.audit)
	}
}

func TestCreateWithoutMatchAsksForClarification(t *testing.T) {
	service := newTestService(&fakeStore{}, &fakeMatcher{}, &fakeConsent{allowed: true}, &fakeCommunity{member: true})
	detail, err := service.Create(context.Background(), uuid.New(), CreateInput{CommunityID: uuid.New(), Text: "Ich suche jemanden, der mir hilft."})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if detail.Request.Status != domain.RequestNoMatch {
		t.Errorf("status = %s, want NO_MATCH", detail.Request.Status)
	}
	if detail.Clarification == "" {
		t.Error("Create() expected a clarifying question when no keywords were identified")
	}
}

func TestCreateWithMatchDoesNotAskForClarification(t *testing.T) {
	match := &domain.MatchResult{
		TargetID: uuid.New(), MutualContactID: uuid.New(), Score: 0.9, ScoreVersion: "v1",
		MatchedSkills: []string{"UI Design"},
	}
	service := newTestService(&fakeStore{}, &fakeMatcher{result: match}, &fakeConsent{allowed: true}, &fakeCommunity{member: true})
	detail, err := service.Create(context.Background(), uuid.New(), CreateInput{CommunityID: uuid.New(), Text: "Ich suche UI-Design Feedback."})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if detail.Request.Status != domain.RequestWaitingForIntro {
		t.Errorf("status = %s, want WAITING_FOR_INTRO", detail.Request.Status)
	}
	if detail.Clarification != "" {
		t.Errorf("Clarification = %q, want empty for a keyword-based match", detail.Clarification)
	}
}

func TestCreateWithMatchStoresAtomicProposal(t *testing.T) {
	requester, community, target, contact := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	match := &domain.MatchResult{
		TargetID: target, MutualContactID: contact, Score: 0.9, ScoreVersion: "v1",
		Reasons: []string{"reason"}, MatchedSkills: []string{"UI Design"},
	}
	var saved struct {
		request domain.Request
		cand    *domain.MatchCandidate
		intro   *domain.IntroRequest
		note    *domain.Notification
	}
	store := &fakeStore{saveNew: func(r domain.Request, c *domain.MatchCandidate, i *domain.IntroRequest, n *domain.Notification) error {
		saved.request, saved.cand, saved.intro, saved.note = r, c, i, n
		return nil
	}}
	service := newTestService(store, &fakeMatcher{result: match}, &fakeConsent{allowed: true}, &fakeCommunity{member: true})
	detail, err := service.Create(context.Background(), requester, CreateInput{CommunityID: community, Text: "Ich suche UI-Design Feedback."})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if detail.Request.Status != domain.RequestWaitingForIntro {
		t.Errorf("status = %s, want WAITING_FOR_INTRO", detail.Request.Status)
	}
	if saved.cand == nil || saved.intro == nil || saved.note == nil {
		t.Fatal("expected candidate, intro and notification to be stored")
	}
	if saved.cand.TargetID != target || saved.intro.MutualContactID != contact {
		t.Errorf("proposal mismatch: %+v %+v", saved.cand, saved.intro)
	}
	if saved.note.UserID != contact || saved.note.EntityID != saved.intro.ID {
		t.Errorf("notification mismatch: %+v", saved.note)
	}
	if saved.intro.ExpiresAt.Sub(saved.intro.CreatedAt) != 72*time.Hour {
		t.Errorf("intro expiry = %s, want 72h", saved.intro.ExpiresAt.Sub(saved.intro.CreatedAt))
	}
}

func TestGetChecksOwnership(t *testing.T) {
	owner, stranger := uuid.New(), uuid.New()
	store := &fakeStore{getRequest: func(uuid.UUID) (domain.Request, error) {
		return domain.Request{ID: uuid.New(), RequesterID: owner, Status: domain.RequestNoMatch}, nil
	}}
	service := newTestService(store, &fakeMatcher{}, &fakeConsent{}, &fakeCommunity{})
	if _, err := service.Get(context.Background(), stranger, uuid.New()); domain.CodeOf(err) != domain.CodeForbidden {
		t.Fatalf("Get() error = %v, want FORBIDDEN", err)
	}
}

func TestGetHidesTargetUntilApproved(t *testing.T) {
	requester, target, contact := uuid.New(), uuid.New(), uuid.New()
	candidate := &domain.MatchCandidate{ID: uuid.New(), TargetID: target, MutualContactID: contact}
	intro := &domain.IntroRequest{ID: uuid.New(), Status: domain.IntroPending}
	store := &fakeStore{
		getRequest: func(uuid.UUID) (domain.Request, error) {
			return domain.Request{RequesterID: requester, Status: domain.RequestWaitingForIntro}, nil
		},
		latestCandidate:  func(uuid.UUID) (*domain.MatchCandidate, error) { return candidate, nil },
		introByCandidate: func(uuid.UUID) (*domain.IntroRequest, error) { return intro, nil },
		userSummary: func(id uuid.UUID) (domain.UserSummary, error) {
			return domain.UserSummary{ID: id, DisplayName: "Person"}, nil
		},
	}
	service := newTestService(store, &fakeMatcher{}, &fakeConsent{}, &fakeCommunity{})
	detail, err := service.Get(context.Background(), requester, uuid.New())
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if detail.Target != nil {
		t.Fatalf("target leaked before approval: %+v", detail.Target)
	}
	if detail.Contact == nil || detail.Contact.ID != contact {
		t.Errorf("contact = %+v, want mutual contact", detail.Contact)
	}

	store.getRequest = func(uuid.UUID) (domain.Request, error) {
		return domain.Request{RequesterID: requester, Status: domain.RequestChatActive}, nil
	}
	detail, err = service.Get(context.Background(), requester, uuid.New())
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if detail.Target == nil || detail.Target.ID != target {
		t.Errorf("target = %+v, want reveal after approval", detail.Target)
	}
}

func TestRematchEnforcesAttemptLimit(t *testing.T) {
	requester := uuid.New()
	store := &fakeStore{getRequest: func(uuid.UUID) (domain.Request, error) {
		return domain.Request{RequesterID: requester, Status: domain.RequestIntroDeclined, Attempts: 3}, nil
	}}
	service := newTestService(store, &fakeMatcher{}, &fakeConsent{allowed: true}, &fakeCommunity{})
	_, err := service.Rematch(context.Background(), requester, uuid.New())
	if domain.CodeOf(err) != domain.CodeQuotaExceeded {
		t.Fatalf("Rematch() error = %v, want QUOTA_EXCEEDED", err)
	}
}

func TestRematchWithoutCandidateRecordsAttempt(t *testing.T) {
	requester, requestID := uuid.New(), uuid.New()
	called := false
	store := &fakeStore{
		getRequest: func(uuid.UUID) (domain.Request, error) {
			return domain.Request{ID: requestID, RequesterID: requester, Status: domain.RequestExpired, Attempts: 1}, nil
		},
		updateAttempt: func(id, actor uuid.UUID, from []domain.RequestStatus, to domain.RequestStatus, attempts int, _ *time.Time, _ time.Time) error {
			called = true
			if id != requestID || actor != requester || to != domain.RequestNoMatch || attempts != 2 {
				t.Errorf("unexpected update: %s %s %v %s %d", id, actor, from, to, attempts)
			}
			return nil
		},
	}
	service := newTestService(store, &fakeMatcher{}, &fakeConsent{allowed: true}, &fakeCommunity{})
	detail, err := service.Rematch(context.Background(), requester, requestID)
	if err != nil {
		t.Fatalf("Rematch() error = %v", err)
	}
	if !called || detail.Request.Status != domain.RequestNoMatch || detail.Request.Attempts != 2 {
		t.Errorf("unexpected result: called=%v detail=%+v", called, detail.Request)
	}
}

func TestRematchStoresNextProposal(t *testing.T) {
	requester, requestID, target, contact := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	store := &fakeStore{
		getRequest: func(uuid.UUID) (domain.Request, error) {
			return domain.Request{ID: requestID, RequesterID: requester, Status: domain.RequestExpired, Attempts: 1}, nil
		},
		saveRematch: func(r domain.Request, c domain.MatchCandidate, i *domain.IntroRequest, n domain.Notification) error {
			if r.Status != domain.RequestWaitingForIntro || r.Attempts != 2 {
				t.Errorf("unexpected request: %+v", r)
			}
			if c.TargetID != target || i.MutualContactID != contact || n.UserID != contact {
				t.Errorf("unexpected proposal: %+v %+v %+v", c, i, n)
			}
			return nil
		},
	}
	match := &domain.MatchResult{TargetID: target, MutualContactID: contact, Score: 0.8}
	service := newTestService(store, &fakeMatcher{result: match}, &fakeConsent{allowed: true}, &fakeCommunity{})
	detail, err := service.Rematch(context.Background(), requester, requestID)
	if err != nil {
		t.Fatalf("Rematch() error = %v", err)
	}
	if detail.Request.Status != domain.RequestWaitingForIntro || detail.Request.Attempts != 2 {
		t.Errorf("unexpected detail: %+v", detail.Request)
	}
}

func TestCancelAndCompleteDelegate(t *testing.T) {
	requester, requestID := uuid.New(), uuid.New()
	var cancelled, completed bool
	store := &fakeStore{
		cancel: func(id, actor uuid.UUID, _ time.Time) error {
			cancelled = id == requestID && actor == requester
			return nil
		},
		complete: func(id, actor uuid.UUID, _ time.Time) error {
			completed = id == requestID && actor == requester
			return nil
		},
	}
	service := newTestService(store, &fakeMatcher{}, &fakeConsent{}, &fakeCommunity{})
	if err := service.Cancel(context.Background(), requester, requestID); err != nil || !cancelled {
		t.Fatalf("Cancel() = %v, called=%v", err, cancelled)
	}
	if err := service.Complete(context.Background(), requester, requestID); err != nil || !completed {
		t.Fatalf("Complete() = %v, called=%v", err, completed)
	}
}

func TestMatcherErrorsAreReturned(t *testing.T) {
	boom := errors.New("boom")
	service := newTestService(&fakeStore{}, &fakeMatcher{err: boom}, &fakeConsent{allowed: true}, &fakeCommunity{member: true})
	if _, err := service.Create(context.Background(), uuid.New(), CreateInput{CommunityID: uuid.New(), Text: "UI Design"}); !errors.Is(err, boom) {
		t.Fatalf("Create() error = %v, want matcher error", err)
	}
}
