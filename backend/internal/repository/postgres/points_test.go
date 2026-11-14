package postgres

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// openTestDB connects to a disposable database named by
// CONNECT_TEST_DATABASE_URL and skips the test when none is configured, so
// unit test runs never need a real database.
func openTestDB(t *testing.T) *DB {
	t.Helper()
	dsn := os.Getenv("CONNECT_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("CONNECT_TEST_DATABASE_URL not set; skipping repository integration test")
	}
	ctx := context.Background()
	db, err := Open(ctx, dsn)
	require.NoError(t, err)
	t.Cleanup(db.Close)
	require.NoError(t, db.Migrate(ctx))
	return db
}

func insertTestUser(t *testing.T, db *DB) uuid.UUID {
	t.Helper()
	id := uuid.New()
	_, err := db.pool.Exec(context.Background(), `INSERT INTO users (id, email, password_hash, display_name)
		VALUES ($1, $2, 'x', 'Points Test')`, id, id.String()+"@example.test")
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = db.pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, id)
	})
	return id
}

func TestOpenPointAccountGrantsExactlyOnceUnderConcurrency(t *testing.T) {
	db := openTestDB(t)
	userID := insertTestUser(t, db)
	now := time.Now().UTC().Truncate(time.Microsecond)
	const callers = 8

	var wg sync.WaitGroup
	createdCount := make(chan bool, callers)
	for range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			account, created, err := db.OpenPointAccount(context.Background(), userID, uuid.New(), 100, now)
			assert.NoError(t, err)
			assert.Equal(t, 100, account.Balance)
			createdCount <- created
		}()
	}
	wg.Wait()
	close(createdCount)

	created := 0
	for c := range createdCount {
		if c {
			created++
		}
	}
	assert.Equal(t, 1, created)
	txs, err := db.ListPointTransactions(context.Background(), userID, 10)
	require.NoError(t, err)
	require.Len(t, txs, 1)
	assert.Equal(t, domain.PointGrant, txs[0].Kind)
	assert.Equal(t, 100, txs[0].Amount)
	assert.Nil(t, txs[0].DealID)
}

func TestOpenPointAccountWithZeroStartBalanceBooksNothing(t *testing.T) {
	db := openTestDB(t)
	userID := insertTestUser(t, db)

	account, created, err := db.OpenPointAccount(context.Background(), userID, uuid.New(), 0, time.Now().UTC())

	require.NoError(t, err)
	assert.True(t, created)
	assert.Equal(t, 0, account.Balance)
	txs, err := db.ListPointTransactions(context.Background(), userID, 10)
	require.NoError(t, err)
	assert.Empty(t, txs)
}

func TestPointAccountRejectsNegativeBalance(t *testing.T) {
	db := openTestDB(t)
	userID := insertTestUser(t, db)
	_, _, err := db.OpenPointAccount(context.Background(), userID, uuid.New(), 10, time.Now().UTC())
	require.NoError(t, err)

	_, err = db.pool.Exec(context.Background(),
		`UPDATE point_accounts SET balance = balance - 11 WHERE user_id = $1`, userID)

	assert.Equal(t, domain.CodeValidation, domain.CodeOf(mapError(err)))
}
