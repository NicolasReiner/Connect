// Package intro implements the mutual-contact inbox, idempotent decisions and
// the automated 72-hour expiry.
package intro

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

// Store is the persistence contract for intros.
type Store interface {
	ListIntroInbox(ctx context.Context, contactID uuid.UUID, status string, limit int, before *time.Time) ([]domain.IntroInboxItem, error)
	GetIntroDetail(ctx context.Context, introID uuid.UUID) (domain.IntroDetail, error)
	DecideIntro(ctx context.Context, introID, actorID uuid.UUID, approve bool, reason, systemMessage string, now time.Time) (domain.DecideOutcome, error)
	ExpireIntros(ctx context.Context, now time.Time) ([]domain.IntroRequest, error)
	GetChatIDByIntro(ctx context.Context, introID uuid.UUID) (*uuid.UUID, error)
}

// Settings are intro-relevant config values.
type Settings struct {
	SystemMessageTemplate string
}

// Service implements intro use cases.
type Service struct {
	store    Store
	settings Settings
	now      func() time.Time
}

// NewService wires an intro service.
func NewService(store Store, settings Settings) *Service {
	return &Service{store: store, settings: settings, now: time.Now}
}

// Inbox lists intros assigned to the caller.
func (s *Service) Inbox(ctx context.Context, contactID uuid.UUID, status string, limit int, before *time.Time) ([]domain.IntroInboxItem, error) {
	if limit < 1 || limit > 100 {
		limit = 30
	}
	status = strings.ToUpper(strings.TrimSpace(status))
	switch domain.IntroStatus(status) {
	case "", domain.IntroPending, domain.IntroApproved, domain.IntroDeclined,
		domain.IntroExpired, domain.IntroCancelled:
	default:
		return nil, domain.NewError(domain.CodeValidation)
	}
	return s.store.ListIntroInbox(ctx, contactID, status, limit, before)
}

// Get returns intro detail if the caller is contact or requester. The boolean
// reports whether the caller is the designated contact (full view).
func (s *Service) Get(ctx context.Context, actorID, introID uuid.UUID) (domain.IntroDetail, bool, error) {
	detail, err := s.store.GetIntroDetail(ctx, introID)
	if err != nil {
		return detail, false, err
	}
	isContact := detail.Intro.MutualContactID == actorID
	if !isContact && detail.Request.RequesterID != actorID {
		return detail, false, domain.NewError(domain.CodeForbidden)
	}
	chatID, err := s.store.GetChatIDByIntro(ctx, introID)
	if err != nil {
		return detail, false, err
	}
	detail.ChatID = chatID
	return detail, isContact, nil
}

// Decide approves or declines an intro. Repeated approval by the same contact
// is idempotent and returns the existing chat.
func (s *Service) Decide(ctx context.Context, actorID, introID uuid.UUID, approve bool, reason string) (domain.DecideOutcome, error) {
	reason = strings.TrimSpace(reason)
	if utf8.RuneCountInString(reason) > 500 {
		return domain.DecideOutcome{}, domain.NewError(domain.CodeValidation)
	}
	detail, err := s.store.GetIntroDetail(ctx, introID)
	if err != nil {
		return domain.DecideOutcome{}, err
	}
	if detail.Intro.MutualContactID != actorID {
		return domain.DecideOutcome{}, domain.NewError(domain.CodeForbidden)
	}
	systemMessage := strings.ReplaceAll(s.settings.SystemMessageTemplate,
		"{{request_text}}", detail.Request.Text)
	now := s.now().UTC()
	return s.store.DecideIntro(ctx, introID, actorID, approve, reason, systemMessage, now)
}

// ExpireAll runs the worker's expiry pass.
func (s *Service) ExpireAll(ctx context.Context) (int, error) {
	expired, err := s.store.ExpireIntros(ctx, s.now().UTC())
	if err != nil {
		return 0, err
	}
	return len(expired), nil
}
