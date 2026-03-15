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

func setupPurchaseRepoTestDB(t *testing.T) (*postgres.PurchaseRepository, *postgres.TxManager, *sql.DB) {
	t.Helper()

	migrationsDir := filepath.Clean(filepath.Join("..", "..", "..", "migrations"))
	db := testdb.Setup(t, migrationsDir)

	return postgres.NewPurchaseRepository(db), postgres.NewTxManager(db), db
}

func TestPurchaseRepository_ListByUserID_ReturnsEmptyWhenNoPurchases(t *testing.T) {
	// Arrange
	repo, _, db := setupPurchaseRepoTestDB(t)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "alice", "hash-1", 1000)

	// Act
	items, err := repo.ListByUserID(context.Background(), 1)

	// Assert
	require.NoError(t, err)
	assert.Empty(t, items)
}

func TestPurchaseRepository_ListByUserID_ReturnsSortedInventory(t *testing.T) {
	// Arrange
	repo, _, db := setupPurchaseRepoTestDB(t)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "alice", "hash-1", 1000)
	testdb.MustExec(t, db, `INSERT INTO purchases (user_id, merch_item_id, quantity) VALUES ($1, $2, $3)`, 1, 1, 2)
	testdb.MustExec(t, db, `INSERT INTO purchases (user_id, merch_item_id, quantity) VALUES ($1, $2, $3)`, 1, 2, 1)

	// Act
	items, err := repo.ListByUserID(context.Background(), 1)

	// Assert
	require.NoError(t, err)
	require.Len(t, items, 2)
	assert.Equal(t, "cup", items[0].Type)
	assert.Equal(t, 1, items[0].Quantity)
	assert.Equal(t, "t-shirt", items[1].Type)
	assert.Equal(t, 2, items[1].Quantity)
}

func TestPurchaseRepository_AddOrIncrement_InsertsPurchase(t *testing.T) {
	// Arrange
	repo, _, db := setupPurchaseRepoTestDB(t)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "alice", "hash-1", 1000)

	// Act
	err := repo.AddOrIncrement(context.Background(), 1, 1)

	// Assert
	require.NoError(t, err)

	var quantity int
	require.NoError(t, db.QueryRow(`SELECT quantity FROM purchases WHERE user_id = $1 AND merch_item_id = $2`, 1, 1).Scan(&quantity))
	assert.Equal(t, 1, quantity)
}

func TestPurchaseRepository_AddOrIncrement_IncrementsExistingPurchase(t *testing.T) {
	// Arrange
	repo, _, db := setupPurchaseRepoTestDB(t)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "alice", "hash-1", 1000)
	testdb.MustExec(t, db, `INSERT INTO purchases (user_id, merch_item_id, quantity) VALUES ($1, $2, $3)`, 1, 1, 2)

	// Act
	err := repo.AddOrIncrement(context.Background(), 1, 1)

	// Assert
	require.NoError(t, err)

	var quantity int
	require.NoError(t, db.QueryRow(`SELECT quantity FROM purchases WHERE user_id = $1 AND merch_item_id = $2`, 1, 1).Scan(&quantity))
	assert.Equal(t, 3, quantity)
}

func TestPurchaseRepository_AddOrIncrement_UsesTransactionExecutor(t *testing.T) {
	// Arrange
	repo, txManager, db := setupPurchaseRepoTestDB(t)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "alice", "hash-1", 1000)

	// Act
	err := txManager.WithinTransaction(context.Background(), func(txCtx context.Context) error {
		return repo.AddOrIncrement(txCtx, 1, 2)
	})

	// Assert
	require.NoError(t, err)

	var quantity int
	require.NoError(t, db.QueryRow(`SELECT quantity FROM purchases WHERE user_id = $1 AND merch_item_id = $2`, 1, 2).Scan(&quantity))
	assert.Equal(t, 1, quantity)
}
