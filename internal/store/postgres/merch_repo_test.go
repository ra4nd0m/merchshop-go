package postgres_test

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/ra4nd0m/merchshop-go/internal/store/postgres"
	"github.com/ra4nd0m/merchshop-go/test/helpers/testdb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupRepoTestDB(t *testing.T) (*postgres.MerchRepository, *sql.DB) {
	t.Helper()

	migrationsDir := filepath.Clean(filepath.Join("..", "..", "..", "migrations"))
	db := testdb.Setup(t, migrationsDir)

	return postgres.NewMerchRepository(db), db
}

func uniqueMerchName(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}

func TestMerchRepository_GetByName_ReturnsItemWhenExists(t *testing.T) {
	// Arrange
	repo, db := setupRepoTestDB(t)
	itemName := uniqueMerchName("repo-test-item")
	testdb.MustExec(t, db, `INSERT INTO merch_items (name, price) VALUES ($1, $2)`, itemName, 777)

	// Act
	item, found, err := repo.GetByName(context.Background(), itemName)

	// Assert
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, itemName, item.Name)
	assert.Equal(t, 777, item.Price)
	assert.NotZero(t, item.ID)
	assert.False(t, item.CreatedAt.IsZero())
}

func TestMerchRepository_GetByName_ReturnsNotFoundWhenMissing(t *testing.T) {
	// Arrange
	repo, _ := setupRepoTestDB(t)

	// Act
	item, found, err := repo.GetByName(context.Background(), "definitely-not-existing")

	// Assert
	require.NoError(t, err)
	assert.False(t, found)
	assert.Zero(t, item.ID)
	assert.Equal(t, "", item.Name)
	assert.Zero(t, item.Price)
	assert.True(t, item.CreatedAt.IsZero())
}

func TestMerchRepository_GetByName_UsesTransactionExecutor(t *testing.T) {
	// Arrange
	repo, db := setupRepoTestDB(t)
	txManager := postgres.NewTxManager(db)
	itemName := uniqueMerchName("repo-test-in-tx")
	testdb.MustExec(t, db, `INSERT INTO merch_items (name, price) VALUES ($1, $2)`, itemName, 555)

	// Act
	err := txManager.WithinTransaction(context.Background(), func(txCtx context.Context) error {
		item, found, getErr := repo.GetByName(txCtx, itemName)

		require.NoError(t, getErr)
		assert.True(t, found)
		assert.Equal(t, itemName, item.Name)
		assert.Equal(t, 555, item.Price)

		return nil
	})

	// Assert
	require.NoError(t, err)
}

func TestMerchRepository_GetByName_ReturnsWrappedErrorWhenDBIsClosed(t *testing.T) {
	// Arrange
	repo, db := setupRepoTestDB(t)
	require.NoError(t, db.Close())

	// Act
	item, found, err := repo.GetByName(context.Background(), "any")

	// Assert
	require.Error(t, err)
	assert.ErrorContains(t, err, "query merch item by name")
	assert.False(t, found)
	assert.Zero(t, item.ID)
}
