package points

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type openCall struct {
	userID, grantID uuid.UUID
	startBalance    int
	now             time.Time
}

type fakeStore struct {
	account  domain.PointAccount
	created  bool
	openErr  error
	txs      []domain.PointTransaction
	listErr  error
	opens    []openCall
	limits   []int
	audit    []domain.AuditEvent
	auditErr error
}

func (f *fakeStore) OpenPointAccount(_ context.Context, userID, grantID uuid.UUID, startBalance int, now time.Time) (domain.PointAccount, bool, error) {
	f.opens = append(f.opens, openCall{userID, grantID, startBalance, now})
	return f.account, f.created, f.openErr
}

func (f *fakeStore) ListPointTransactions(_ context.Context, _ uuid.UUID, limit int) ([]domain.PointTransaction, error) {
	f.limits = append(f.limits, limit)
	return f.txs, f.listErr
}

func (f *fakeStore) AppendAudit(_ context.Context, event domain.AuditEvent) error {
	f.audit = append(f.audit, event)
	return f.auditErr
}

var fixedNow = time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)

func newTestService(store Store) (*Service, uuid.UUID) {
	service := NewService(store, Settings{StartBalance: 100, HistoryLimit: 20})
	service.now = func() time.Time { return fixedNow }
	id := uuid.New()
	service.newID = func() uuid.UUID { return id }
	return service, id
}

func TestOverview(t *testing.T) {
	userID := uuid.New()
	account := domain.PointAccount{UserID: userID, Balance: 100}
	grant := domain.PointTransaction{ID: uuid.New(), UserID: userID, Kind: domain.PointGrant, Amount: 100}
	storeErr := errors.New("db down")
	tests := []struct {
		name      string
		store     *fakeStore
		wantErr   error
		wantAudit int
		wantList  bool
	}{
		{name: "first call opens the account and audits the grant",
			store:     &fakeStore{account: account, created: true, txs: []domain.PointTransaction{grant}},
			wantAudit: 1, wantList: true},
		{name: "later calls do not audit again",
			store:     &fakeStore{account: account, txs: []domain.PointTransaction{grant}},
			wantAudit: 0, wantList: true},
		{name: "a failed audit write does not hide the balance",
			store:     &fakeStore{account: account, created: true, auditErr: storeErr, txs: []domain.PointTransaction{grant}},
			wantAudit: 1, wantList: true},
		{name: "open error is returned without listing",
			store:   &fakeStore{openErr: storeErr},
			wantErr: storeErr},
		{name: "list error is returned",
			store:   &fakeStore{account: account, listErr: storeErr},
			wantErr: storeErr, wantList: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, _ := newTestService(tt.store)

			got, err := service.Overview(context.Background(), userID)

			assert.Len(t, tt.store.audit, tt.wantAudit)
			assert.Equal(t, tt.wantList, len(tt.store.limits) == 1)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				assert.Equal(t, domain.PointsOverview{}, got)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, account, got.Account)
			assert.Equal(t, tt.store.txs, got.Transactions)
		})
	}
}

func TestOverviewPassesSettingsToStore(t *testing.T) {
	store := &fakeStore{created: true}
	service, id := newTestService(store)
	userID := uuid.New()

	_, err := service.Overview(context.Background(), userID)

	require.NoError(t, err)
	require.Len(t, store.opens, 1)
	assert.Equal(t, openCall{userID: userID, grantID: id, startBalance: 100, now: fixedNow}, store.opens[0])
	assert.Equal(t, []int{20}, store.limits)
	event := store.audit[0]
	assert.Equal(t, "points.account_opened", event.Action)
	assert.Equal(t, userID, event.EntityID)
	assert.Equal(t, &userID, event.ActorID)
	assert.Equal(t, map[string]string{"start_balance": "100"}, event.Metadata)
}
