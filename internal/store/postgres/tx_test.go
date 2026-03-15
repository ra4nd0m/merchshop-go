package postgres_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"github.com/ra4nd0m/merchshop-go/internal/store/postgres"
	"github.com/ra4nd0m/merchshop-go/test/helpers/testdb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTxTestDB(t *testing.T) (*postgres.TxManager, *postgres.UserRepository, *sql.DB) {
	t.Helper()

	migrationsDir := filepath.Clean(filepath.Join("..", "..", "..", "migrations"))
	db := testdb.Setup(t, migrationsDir)

	return postgres.NewTxManager(db), postgres.NewUserRepository(db), db
}

func TestTxManager_WithinTransaction_CommitsChanges(t *testing.T) {
	// Arrange
	txManager, userRepo, _ := setupTxTestDB(t)

	// Act
	err := txManager.WithinTransaction(context.Background(), func(txCtx context.Context) error {
		_, createErr := userRepo.Create(txCtx, "alice", "hash-1")
		return createErr
	})

	// Assert
	require.NoError(t, err)
	user, found, getErr := userRepo.GetByUsername(context.Background(), "alice")
	require.NoError(t, getErr)
	assert.True(t, found)
	assert.Equal(t, "alice", user.Username)
}

func TestTxManager_WithinTransaction_RollsBackOnCallbackError(t *testing.T) {
	// Arrange
	txManager, userRepo, _ := setupTxTestDB(t)
	expectedErr := errors.New("callback failed")

	// Act
	err := txManager.WithinTransaction(context.Background(), func(txCtx context.Context) error {
		_, createErr := userRepo.Create(txCtx, "bob", "hash-2")
		require.NoError(t, createErr)
		return expectedErr
	})

	// Assert
	require.ErrorIs(t, err, expectedErr)
	user, found, getErr := userRepo.GetByUsername(context.Background(), "bob")
	require.NoError(t, getErr)
	assert.False(t, found)
	assert.Zero(t, user.ID)
}
