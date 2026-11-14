// Package deal implements agreeing on a price in virtual points inside an
// intro chat: offers, counter-offers, accepting or declining an offer,
// completing the job and declining the job.
package deal

import (
	"context"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

// Store is the persistence contract for deals. Every method is one atomic
// state transition including its point bookings and system message.
type Store interface {
	CreateOffer(ctx context.Context, in domain.OfferInput) (domain.DealEvent, error)
	DecideOffer(ctx context.Context, in domain.DecisionInput) (domain.DealEvent, error)
	CompleteChat(ctx context.Context, in domain.CloseInput) (domain.DealEvent, error)
	DeclineJob(ctx context.Context, in domain.CloseInput) (domain.DealEvent, error)
}

// Templates are the system message texts; "{{amount}}" is replaced.
type Templates struct {
	Offered       string
	Accepted      string
	Declined      string
	Withdrawn     string
	Completed     string
	ChatCompleted string
	JobDeclined   string
}

// Settings are the deal-relevant config values.
type Settings struct {
	MaxOffer      int
	MaxNoteLength int
	StartBalance  int
	Templates     Templates
}

// Service implements deal use cases.
type Service struct {
	store    Store
	settings Settings
	now      func() time.Time
}

// NewService wires a deal service.
func NewService(store Store, settings Settings) *Service {
	return &Service{store: store, settings: settings, now: time.Now}
}

// Offer proposes a price; an open offer in the same chat is replaced.
func (s *Service) Offer(ctx context.Context, actorID, chatID uuid.UUID, amount int, note string) (domain.DealEvent, error) {
	note = strings.TrimSpace(note)
	if amount < 1 || amount > s.settings.MaxOffer || utf8.RuneCountInString(note) > s.settings.MaxNoteLength {
		return domain.DealEvent{}, domain.NewError(domain.CodeValidation)
	}
	return s.store.CreateOffer(ctx, domain.OfferInput{
		ChatID: chatID, ActorID: actorID, Amount: amount, Note: note,
		Render: render(s.settings.Templates.Offered), Now: s.now().UTC(),
	})
}

// Decide accepts, declines or withdraws an open offer.
func (s *Service) Decide(ctx context.Context, actorID, dealID uuid.UUID, decision domain.OfferDecision) (domain.DealEvent, error) {
	templates := map[domain.OfferDecision]string{
		domain.DecisionAccept:   s.settings.Templates.Accepted,
		domain.DecisionDecline:  s.settings.Templates.Declined,
		domain.DecisionWithdraw: s.settings.Templates.Withdrawn,
	}
	template, ok := templates[decision]
	if !ok {
		return domain.DealEvent{}, domain.NewError(domain.CodeValidation)
	}
	return s.store.DecideOffer(ctx, domain.DecisionInput{
		DealID: dealID, ActorID: actorID, Decision: decision,
		StartBalance: s.settings.StartBalance, Render: render(template), Now: s.now().UTC(),
	})
}

// Complete lets the requester finish the job and close the chat; an accepted
// deal pays the target.
func (s *Service) Complete(ctx context.Context, actorID, chatID uuid.UUID) (domain.DealEvent, error) {
	completed := render(s.settings.Templates.Completed)
	chatOnly := render(s.settings.Templates.ChatCompleted)
	return s.store.CompleteChat(ctx, domain.CloseInput{
		ChatID: chatID, ActorID: actorID, StartBalance: s.settings.StartBalance, Now: s.now().UTC(),
		Render: func(d domain.Deal) string {
			if d.Status == domain.DealCompleted {
				return completed(d)
			}
			return chatOnly(d)
		},
	})
}

// DeclineJob lets the target turn the job down; the chat is closed and
// reserved points go back to the requester.
func (s *Service) DeclineJob(ctx context.Context, actorID, chatID uuid.UUID) (domain.DealEvent, error) {
	return s.store.DeclineJob(ctx, domain.CloseInput{
		ChatID: chatID, ActorID: actorID, StartBalance: s.settings.StartBalance,
		Render: render(s.settings.Templates.JobDeclined), Now: s.now().UTC(),
	})
}

func render(template string) domain.DealRenderer {
	return func(d domain.Deal) string {
		return strings.ReplaceAll(template, "{{amount}}", strconv.Itoa(d.Amount))
	}
}
