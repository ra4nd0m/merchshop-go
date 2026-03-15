package postgres_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/ra4nd0m/merchshop-go/internal/store/postgres"
	"github.com/ra4nd0m/merchshop-go/test/helpers/testdb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTransferRepoTestDB(t *testing.T) (*postgres.TransferRepository, *postgres.TxManager, *sql.DB) {
	t.Helper()

	migrationsDir := filepath.Clean(filepath.Join("..", "..", "..", "migrations"))
	db := testdb.Setup(t, migrationsDir)

	return postgres.NewTransferRepository(db), postgres.NewTxManager(db), db
}

func TestTransferRepository_Create_InsertsTransfer(t *testing.T) {
	// Arrange
	repo, _, db := setupTransferRepoTestDB(t)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "alice", "hash-1", 1000)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "bob", "hash-2", 1000)

	// Act
	err := repo.Create(context.Background(), 1, 2, 35)

	// Assert
	require.NoError(t, err)

	var amount int
	require.NoError(t, db.QueryRow(`SELECT amount FROM coin_transfers WHERE sender_id = $1 AND receiver_id = $2`, 1, 2).Scan(&amount))
	assert.Equal(t, 35, amount)
}

func TestTransferRepository_Create_UsesTransactionExecutor(t *testing.T) {
	// Arrange
	repo, txManager, db := setupTransferRepoTestDB(t)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "alice", "hash-1", 1000)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "bob", "hash-2", 1000)

	// Act
	err := txManager.WithinTransaction(context.Background(), func(txCtx context.Context) error {
		return repo.Create(txCtx, 1, 2, 40)
	})

	// Assert
	require.NoError(t, err)

	var amount int
	require.NoError(t, db.QueryRow(`SELECT amount FROM coin_transfers WHERE sender_id = $1 AND receiver_id = $2`, 1, 2).Scan(&amount))
	assert.Equal(t, 40, amount)
}

func TestTransferRepository_ListReceivedByUserID_ReturnsEmptyWhenNoTransfers(t *testing.T) {
	// Arrange
	repo, _, db := setupTransferRepoTestDB(t)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "alice", "hash-1", 1000)

	// Act
	items, err := repo.ListReceivedByUserID(context.Background(), 1)

	// Assert
	require.NoError(t, err)
	assert.Empty(t, items)
}

func TestTransferRepository_ListReceivedByUserID_AggregatesAndOrdersTransfers(t *testing.T) {
	// Arrange
	repo, _, db := setupTransferRepoTestDB(t)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "zoe", "hash-1", 1000)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "anna", "hash-2", 1000)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "mike", "hash-3", 1000)
	testdb.MustExec(t, db, `INSERT INTO coin_transfers (sender_id, receiver_id, amount) VALUES ($1, $2, $3)`, 1, 3, 10)
	testdb.MustExec(t, db, `INSERT INTO coin_transfers (sender_id, receiver_id, amount) VALUES ($1, $2, $3)`, 2, 3, 20)
	testdb.MustExec(t, db, `INSERT INTO coin_transfers (sender_id, receiver_id, amount) VALUES ($1, $2, $3)`, 2, 3, 5)

	// Act
	items, err := repo.ListReceivedByUserID(context.Background(), 3)

	// Assert
	require.NoError(t, err)
	require.Len(t, items, 2)
	assert.Equal(t, "anna", items[0].FromUser)
	assert.Equal(t, 25, items[0].Amount)
	assert.Equal(t, "zoe", items[1].FromUser)
	assert.Equal(t, 10, items[1].Amount)
}

func TestTransferRepository_ListSentByUserID_ReturnsEmptyWhenNoTransfers(t *testing.T) {
	// Arrange
	repo, _, db := setupTransferRepoTestDB(t)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "alice", "hash-1", 1000)

	// Act
	items, err := repo.ListSentByUserID(context.Background(), 1)

	// Assert
	require.NoError(t, err)
	assert.Empty(t, items)
}

func TestTransferRepository_ListSentByUserID_AggregatesAndOrdersTransfers(t *testing.T) {
	// Arrange
	repo, _, db := setupTransferRepoTestDB(t)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "mike", "hash-1", 1000)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "zoe", "hash-2", 1000)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "anna", "hash-3", 1000)
	testdb.MustExec(t, db, `INSERT INTO coin_transfers (sender_id, receiver_id, amount) VALUES ($1, $2, $3)`, 1, 2, 10)
	testdb.MustExec(t, db, `INSERT INTO coin_transfers (sender_id, receiver_id, amount) VALUES ($1, $2, $3)`, 1, 3, 20)
	testdb.MustExec(t, db, `INSERT INTO coin_transfers (sender_id, receiver_id, amount) VALUES ($1, $2, $3)`, 1, 3, 5)

	// Act
	items, err := repo.ListSentByUserID(context.Background(), 1)

	// Assert
	require.NoError(t, err)
	require.Len(t, items, 2)
	assert.Equal(t, "anna", items[0].ToUser)
	assert.Equal(t, 25, items[0].Amount)
	assert.Equal(t, "zoe", items[1].ToUser)
	assert.Equal(t, 10, items[1].Amount)
}
