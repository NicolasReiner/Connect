package deal

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeStore struct {
	offers    []domain.OfferInput
	decisions []domain.DecisionInput
	completes []domain.CloseInput
	declines  []domain.CloseInput
	err       error
}

func (f *fakeStore) CreateOffer(_ context.Context, in domain.OfferInput) (domain.DealEvent, error) {
	f.offers = append(f.offers, in)
	return domain.DealEvent{ChatID: in.ChatID}, f.err
}

func (f *fakeStore) DecideOffer(_ context.Context, in domain.DecisionInput) (domain.DealEvent, error) {
	f.decisions = append(f.decisions, in)
	return domain.DealEvent{}, f.err
}

func (f *fakeStore) CompleteChat(_ context.Context, in domain.CloseInput) (domain.DealEvent, error) {
	f.completes = append(f.completes, in)
	return domain.DealEvent{ChatID: in.ChatID}, f.err
}

func (f *fakeStore) DeclineJob(_ context.Context, in domain.CloseInput) (domain.DealEvent, error) {
	f.declines = append(f.declines, in)
	return domain.DealEvent{ChatID: in.ChatID}, f.err
}

var fixedNow = time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)

func newTestService(store Store) *Service {
	service := NewService(store, Settings{
		MaxOffer: 1000, MaxNoteLength: 10, StartBalance: 100,
		Templates: Templates{
			Offered: "offer {{amount}}", Accepted: "accepted {{amount}}", Declined: "declined {{amount}}",
			Withdrawn: "withdrawn {{amount}}", Completed: "completed {{amount}}",
			ChatCompleted: "chat completed", JobDeclined: "job declined",
		},
	})
	// A non-UTC clock proves the service normalizes timestamps.
	service.now = func() time.Time { return fixedNow.In(time.FixedZone("CET", 3600)) }
	return service
}

func TestOfferValidation(t *testing.T) {
	tests := []struct {
		name    string
		amount  int
		note    string
		wantErr bool
	}{
		{name: "minimum amount", amount: 1},
		{name: "maximum amount", amount: 1000},
		{name: "zero amount", amount: 0, wantErr: true},
		{name: "negative amount", amount: -5, wantErr: true},
		{name: "above maximum", amount: 1001, wantErr: true},
		{name: "note at limit counts runes", amount: 5, note: "ääääääääää"},
		{name: "note above limit", amount: 5, note: "12345678901", wantErr: true},
		{name: "surrounding spaces do not count", amount: 5, note: "   1234567890   "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{}

			_, err := newTestService(store).Offer(context.Background(), uuid.New(), uuid.New(), tt.amount, tt.note)

			if tt.wantErr {
				assert.Equal(t, domain.CodeValidation, domain.CodeOf(err))
				assert.Empty(t, store.offers)
				return
			}
			require.NoError(t, err)
			require.Len(t, store.offers, 1)
			assert.Equal(t, strings.TrimSpace(tt.note), store.offers[0].Note)
		})
	}
}

func TestOfferPassesInputToStore(t *testing.T) {
	store := &fakeStore{}
	actor, chat := uuid.New(), uuid.New()

	event, err := newTestService(store).Offer(context.Background(), actor, chat, 50, "")

	require.NoError(t, err)
	assert.Equal(t, chat, event.ChatID)
	in := store.offers[0]
	assert.Equal(t, actor, in.ActorID)
	assert.Equal(t, chat, in.ChatID)
	assert.Equal(t, 50, in.Amount)
	assert.Equal(t, fixedNow, in.Now)
	assert.Equal(t, "offer 50", in.Render(domain.Deal{Amount: 50}))
}

func TestDecide(t *testing.T) {
	tests := []struct {
		decision domain.OfferDecision
		want     string
	}{
		{domain.DecisionAccept, "accepted 70"},
		{domain.DecisionDecline, "declined 70"},
		{domain.DecisionWithdraw, "withdrawn 70"},
	}
	for _, tt := range tests {
		t.Run(string(tt.decision), func(t *testing.T) {
			store := &fakeStore{}
			actor, dealID := uuid.New(), uuid.New()

			_, err := newTestService(store).Decide(context.Background(), actor, dealID, tt.decision)

			require.NoError(t, err)
			in := store.decisions[0]
			assert.Equal(t, tt.want, in.Render(domain.Deal{Amount: 70}))
			in.Render = nil
			assert.Equal(t, domain.DecisionInput{
				DealID: dealID, ActorID: actor, Decision: tt.decision, StartBalance: 100, Now: fixedNow,
			}, in)
		})
	}
}

func TestDecideRejectsUnknownDecision(t *testing.T) {
	store := &fakeStore{}

	_, err := newTestService(store).Decide(context.Background(), uuid.New(), uuid.New(), "pay")

	assert.Equal(t, domain.CodeValidation, domain.CodeOf(err))
	assert.Empty(t, store.decisions)
}

func TestCompleteRendersByOutcome(t *testing.T) {
	store := &fakeStore{}
	actor, chat := uuid.New(), uuid.New()

	_, err := newTestService(store).Complete(context.Background(), actor, chat)

	require.NoError(t, err)
	in := store.completes[0]
	assert.Equal(t, actor, in.ActorID)
	assert.Equal(t, chat, in.ChatID)
	assert.Equal(t, 100, in.StartBalance)
	assert.Equal(t, fixedNow, in.Now)
	assert.Equal(t, "completed 40", in.Render(domain.Deal{Amount: 40, Status: domain.DealCompleted}))
	assert.Equal(t, "chat completed", in.Render(domain.Deal{Amount: 40, Status: domain.DealWithdrawn}))
	assert.Equal(t, "chat completed", in.Render(domain.Deal{}))
}

func TestDeclineJob(t *testing.T) {
	store := &fakeStore{}
	actor, chat := uuid.New(), uuid.New()

	_, err := newTestService(store).DeclineJob(context.Background(), actor, chat)

	require.NoError(t, err)
	in := store.declines[0]
	assert.Equal(t, actor, in.ActorID)
	assert.Equal(t, chat, in.ChatID)
	assert.Equal(t, 100, in.StartBalance)
	assert.Equal(t, fixedNow, in.Now)
	assert.Equal(t, "job declined", in.Render(domain.Deal{}))
}

func TestStoreErrorsArePassedThrough(t *testing.T) {
	storeErr := domain.NewError(domain.CodeInsufficientPoints)
	service := newTestService(&fakeStore{err: storeErr})
	ctx := context.Background()
	calls := map[string]func() error{
		"offer": func() error {
			_, err := service.Offer(ctx, uuid.New(), uuid.New(), 5, "")
			return err
		},
		"decide": func() error {
			_, err := service.Decide(ctx, uuid.New(), uuid.New(), domain.DecisionAccept)
			return err
		},
		"complete": func() error {
			_, err := service.Complete(ctx, uuid.New(), uuid.New())
			return err
		},
		"decline job": func() error {
			_, err := service.DeclineJob(ctx, uuid.New(), uuid.New())
			return err
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			assert.True(t, errors.Is(call(), storeErr))
		})
	}
}
