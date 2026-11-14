package postgres

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// dealFixture is an active intro chat between a requester and a target.
type dealFixture struct {
	db          *DB
	chatID      uuid.UUID
	requestID   uuid.UUID
	requesterID uuid.UUID
	targetID    uuid.UUID
}

const testStartBalance = 100

func newDealFixture(t *testing.T) dealFixture {
	t.Helper()
	db := openTestDB(t)
	f := dealFixture{db: db, requesterID: insertTestUser(t, db), targetID: insertTestUser(t, db)}
	contactID := insertTestUser(t, db)
	ctx := context.Background()
	communityID, candidateID, introID := uuid.New(), uuid.New(), uuid.New()
	f.requestID, f.chatID = uuid.New(), uuid.New()
	statements := []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO communities (id, name, slug, invite_code_hash) VALUES ($1, 'Test', $2, 'x')`,
			[]any{communityID, communityID.String()}},
		{`INSERT INTO requests (id, requester_id, community_id, text, status) VALUES ($1, $2, $3, 'Hilfe', 'CHAT_ACTIVE')`,
			[]any{f.requestID, f.requesterID, communityID}},
		{`INSERT INTO match_candidates (id, request_id, target_id, mutual_contact_id, score, score_version)
			VALUES ($1, $2, $3, $4, 1, 'v1')`, []any{candidateID, f.requestID, f.targetID, contactID}},
		{`INSERT INTO intro_requests (id, request_id, candidate_id, mutual_contact_id, status, expires_at)
			VALUES ($1, $2, $3, $4, 'APPROVED', now() + interval '1 day')`,
			[]any{introID, f.requestID, candidateID, contactID}},
		{`INSERT INTO chats (id, intro_request_id) VALUES ($1, $2)`, []any{f.chatID, introID}},
		{`INSERT INTO chat_members (chat_id, user_id, role) VALUES ($1, $2, 'requester'), ($1, $3, 'target')`,
			[]any{f.chatID, f.requesterID, f.targetID}},
	}
	for _, s := range statements {
		_, err := db.pool.Exec(ctx, s.sql, s.args...)
		require.NoError(t, err)
	}
	t.Cleanup(func() { _, _ = db.pool.Exec(ctx, `DELETE FROM communities WHERE id = $1`, communityID) })
	return f
}

func renderStatus(d domain.Deal) string { return "deal " + string(d.Status) }

func (f dealFixture) offer(t *testing.T, actor uuid.UUID, amount int) domain.Deal {
	t.Helper()
	event, err := f.db.CreateOffer(context.Background(), domain.OfferInput{
		ChatID: f.chatID, ActorID: actor, Amount: amount, Render: renderStatus, Now: time.Now().UTC(),
	})
	require.NoError(t, err)
	return *event.Deal
}

func (f dealFixture) decide(actor, dealID uuid.UUID, decision domain.OfferDecision) (domain.DealEvent, error) {
	return f.db.DecideOffer(context.Background(), domain.DecisionInput{
		DealID: dealID, ActorID: actor, Decision: decision, StartBalance: testStartBalance,
		Render: renderStatus, Now: time.Now().UTC(),
	})
}

func (f dealFixture) closeInput(actor uuid.UUID) domain.CloseInput {
	return domain.CloseInput{
		ChatID: f.chatID, ActorID: actor, StartBalance: testStartBalance, Render: renderStatus, Now: time.Now().UTC(),
	}
}

// account returns the balance and reserved points and checks the ledger
// invariant: both are fully explained by the user's bookings.
func (f dealFixture) account(t *testing.T, userID uuid.UUID) (int, int) {
	t.Helper()
	var balance, reserved, ledgerBalance, ledgerReserved int
	err := f.db.pool.QueryRow(context.Background(), `SELECT a.balance, a.reserved,
		COALESCE(SUM(t.amount) FILTER (WHERE t.kind IN ('GRANT','RESERVE','RELEASE_IN','REFUND')), 0),
		COALESCE(-SUM(t.amount) FILTER (WHERE t.kind = 'RESERVE'), 0)
		  + COALESCE(SUM(t.amount) FILTER (WHERE t.kind = 'RELEASE_OUT'), 0)
		  - COALESCE(SUM(t.amount) FILTER (WHERE t.kind = 'REFUND'), 0)
		FROM point_accounts a LEFT JOIN point_transactions t ON t.user_id = a.user_id
		WHERE a.user_id = $1 GROUP BY a.balance, a.reserved`, userID).
		Scan(&balance, &reserved, &ledgerBalance, &ledgerReserved)
	require.NoError(t, err)
	assert.Equal(t, ledgerBalance, balance, "balance must match the ledger")
	assert.Equal(t, ledgerReserved, reserved, "reserved must match the ledger")
	return balance, reserved
}

func (f dealFixture) statuses(t *testing.T) (domain.ChatStatus, domain.RequestStatus) {
	t.Helper()
	var chat domain.ChatStatus
	var request domain.RequestStatus
	require.NoError(t, f.db.pool.QueryRow(context.Background(), `SELECT c.status, r.status
		FROM chats c, requests r WHERE c.id = $1 AND r.id = $2`, f.chatID, f.requestID).Scan(&chat, &request))
	return chat, request
}

func TestDealHappyPathTransfersPointsAndClosesChat(t *testing.T) {
	f := newDealFixture(t)
	ctx := context.Background()
	first := f.offer(t, f.requesterID, 50)
	counter := f.offer(t, f.targetID, 60)

	_, err := f.decide(f.requesterID, first.ID, domain.DecisionAccept)
	assert.Equal(t, domain.CodeOfferNotOpen, domain.CodeOf(err), "superseded offer cannot be accepted")
	accepted, err := f.decide(f.requesterID, counter.ID, domain.DecisionAccept)
	require.NoError(t, err)
	assert.Equal(t, domain.DealAccepted, accepted.Deal.Status)
	balance, reserved := f.account(t, f.requesterID)
	assert.Equal(t, []int{40, 60}, []int{balance, reserved})

	_, err = f.db.CompleteChat(ctx, f.closeInput(f.targetID))
	assert.Equal(t, domain.CodeForbidden, domain.CodeOf(err), "only the requester completes")
	done, err := f.db.CompleteChat(ctx, f.closeInput(f.requesterID))
	require.NoError(t, err)

	assert.Equal(t, domain.DealCompleted, done.Deal.Status)
	assert.Equal(t, domain.ChatCompleted, done.ChatStatus)
	assert.Equal(t, "deal COMPLETED", done.Message.Body)
	balance, reserved = f.account(t, f.requesterID)
	assert.Equal(t, []int{40, 0}, []int{balance, reserved})
	balance, reserved = f.account(t, f.targetID)
	assert.Equal(t, []int{160, 0}, []int{balance, reserved})
	chat, request := f.statuses(t)
	assert.Equal(t, domain.ChatCompleted, chat)
	assert.Equal(t, domain.RequestCompleted, request)
	_, err = f.db.SendMessage(ctx, f.chatID, f.requesterID, "noch da?", domain.MessageText, time.Now())
	assert.Equal(t, domain.CodeChatClosed, domain.CodeOf(err))
}

func TestDecliningAnOfferKeepsChatOpen(t *testing.T) {
	f := newDealFixture(t)
	deal := f.offer(t, f.requesterID, 30)

	_, err := f.decide(f.requesterID, deal.ID, domain.DecisionDecline)
	assert.Equal(t, domain.CodeForbidden, domain.CodeOf(err), "offerer cannot decline own offer")
	event, err := f.decide(f.targetID, deal.ID, domain.DecisionDecline)

	require.NoError(t, err)
	assert.Equal(t, domain.DealDeclined, event.Deal.Status)
	chat, request := f.statuses(t)
	assert.Equal(t, domain.ChatActive, chat)
	assert.Equal(t, domain.RequestChatActive, request)
	f.offer(t, f.targetID, 25)
}

func TestDeclineJobRefundsAndClosesChat(t *testing.T) {
	f := newDealFixture(t)
	deal := f.offer(t, f.targetID, 70)
	_, err := f.decide(f.requesterID, deal.ID, domain.DecisionAccept)
	require.NoError(t, err)

	_, err = f.db.DeclineJob(context.Background(), f.closeInput(f.requesterID))
	assert.Equal(t, domain.CodeForbidden, domain.CodeOf(err), "only the target declines the job")
	event, err := f.db.DeclineJob(context.Background(), f.closeInput(f.targetID))

	require.NoError(t, err)
	assert.Equal(t, domain.DealCancelled, event.Deal.Status)
	assert.Equal(t, domain.ChatClosed, event.ChatStatus)
	balance, reserved := f.account(t, f.requesterID)
	assert.Equal(t, []int{100, 0}, []int{balance, reserved})
	chat, request := f.statuses(t)
	assert.Equal(t, domain.ChatClosed, chat)
	assert.Equal(t, domain.RequestClosedByTarget, request)
}

func TestAcceptRequiresEnoughPoints(t *testing.T) {
	f := newDealFixture(t)
	deal := f.offer(t, f.targetID, testStartBalance+1)

	_, err := f.decide(f.requesterID, deal.ID, domain.DecisionAccept)

	assert.Equal(t, domain.CodeInsufficientPoints, domain.CodeOf(err))
	var status domain.DealStatus
	require.NoError(t, f.db.pool.QueryRow(context.Background(),
		`SELECT status FROM chat_deals WHERE id = $1`, deal.ID).Scan(&status))
	assert.Equal(t, domain.DealOffered, status, "failed accept is rolled back")
}

func TestConcurrentAcceptsReserveOnce(t *testing.T) {
	f := newDealFixture(t)
	deal := f.offer(t, f.targetID, 40)
	const callers = 6
	errs := make(chan error, callers)
	var wg sync.WaitGroup
	for range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := f.decide(f.requesterID, deal.ID, domain.DecisionAccept)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)

	succeeded := 0
	for err := range errs {
		if err == nil {
			succeeded++
			continue
		}
		assert.Equal(t, domain.CodeOfferNotOpen, domain.CodeOf(err))
	}
	assert.Equal(t, 1, succeeded)
	balance, reserved := f.account(t, f.requesterID)
	assert.Equal(t, []int{60, 40}, []int{balance, reserved})
}

func TestAcceptedDealBlocksNewOffersAndOutsideClosing(t *testing.T) {
	f := newDealFixture(t)
	ctx := context.Background()
	deal := f.offer(t, f.targetID, 20)
	_, err := f.decide(f.requesterID, deal.ID, domain.DecisionAccept)
	require.NoError(t, err)

	_, err = f.db.CreateOffer(ctx, domain.OfferInput{ChatID: f.chatID, ActorID: f.targetID, Amount: 5,
		Render: renderStatus, Now: time.Now().UTC()})
	assert.Equal(t, domain.CodeDealInProgress, domain.CodeOf(err))
	assert.Equal(t, domain.CodeDealInProgress,
		domain.CodeOf(f.db.CompleteRequest(ctx, f.requestID, f.requesterID, time.Now().UTC())))
	assert.Equal(t, domain.CodeDealInProgress,
		domain.CodeOf(f.db.CancelRequest(ctx, f.requestID, f.requesterID, time.Now().UTC())))
	assert.Equal(t, domain.CodeDealInProgress,
		domain.CodeOf(f.db.LeaveChat(ctx, f.chatID, f.requesterID, time.Now().UTC())))
	chat, request := f.statuses(t)
	assert.Equal(t, domain.ChatActive, chat)
	assert.Equal(t, domain.RequestChatActive, request)
}

func TestTargetLeavingRefundsAcceptedDeal(t *testing.T) {
	f := newDealFixture(t)
	deal := f.offer(t, f.targetID, 35)
	_, err := f.decide(f.requesterID, deal.ID, domain.DecisionAccept)
	require.NoError(t, err)

	require.NoError(t, f.db.LeaveChat(context.Background(), f.chatID, f.targetID, time.Now().UTC()))

	balance, reserved := f.account(t, f.requesterID)
	assert.Equal(t, []int{100, 0}, []int{balance, reserved})
	chat, _ := f.statuses(t)
	assert.Equal(t, domain.ChatClosed, chat)
}

func TestInactiveChatWithLiveDealStaysOpen(t *testing.T) {
	f := newDealFixture(t)
	ctx := context.Background()
	f.offer(t, f.requesterID, 10)
	_, err := f.db.pool.Exec(ctx, `UPDATE chats SET last_activity_at = now() - interval '30 days' WHERE id = $1`, f.chatID)
	require.NoError(t, err)

	_, err = f.db.CompleteInactiveChats(ctx, time.Now().Add(-14*24*time.Hour), time.Now())

	require.NoError(t, err)
	chat, _ := f.statuses(t)
	assert.Equal(t, domain.ChatActive, chat)
}

func TestWithdrawAndChatDetailShowLatestDeal(t *testing.T) {
	f := newDealFixture(t)
	deal := f.offer(t, f.requesterID, 15)

	_, err := f.decide(f.targetID, deal.ID, domain.DecisionWithdraw)
	assert.Equal(t, domain.CodeForbidden, domain.CodeOf(err), "only the offerer withdraws")
	_, err = f.decide(f.requesterID, deal.ID, domain.DecisionWithdraw)
	require.NoError(t, err)

	detail, err := f.db.GetChatDetail(context.Background(), f.chatID, f.targetID, time.Now())
	require.NoError(t, err)
	require.NotNil(t, detail.Deal)
	assert.Equal(t, deal.ID, detail.Deal.ID)
	assert.Equal(t, domain.DealWithdrawn, detail.Deal.Status)
}

func TestAnonymizingAccountRefundsLiveDeal(t *testing.T) {
	f := newDealFixture(t)
	deal := f.offer(t, f.targetID, 45)
	_, err := f.decide(f.requesterID, deal.ID, domain.DecisionAccept)
	require.NoError(t, err)

	require.NoError(t, f.db.AnonymizeAccount(context.Background(), f.targetID, time.Now().UTC()))

	balance, reserved := f.account(t, f.requesterID)
	assert.Equal(t, []int{100, 0}, []int{balance, reserved})
}

func TestNonMemberCannotOffer(t *testing.T) {
	f := newDealFixture(t)
	stranger := insertTestUser(t, f.db)

	_, err := f.db.CreateOffer(context.Background(), domain.OfferInput{ChatID: f.chatID, ActorID: stranger,
		Amount: 5, Render: renderStatus, Now: time.Now().UTC()})

	assert.Equal(t, domain.CodeForbidden, domain.CodeOf(err))
}
