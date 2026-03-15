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

func setupUserRepoTestDB(t *testing.T) (*postgres.UserRepository, *postgres.TxManager, *sql.DB) {
	t.Helper()

	migrationsDir := filepath.Clean(filepath.Join("..", "..", "..", "migrations"))
	db := testdb.Setup(t, migrationsDir)

	return postgres.NewUserRepository(db), postgres.NewTxManager(db), db
}

func TestUserRepository_Create_InsertsUser(t *testing.T) {
	// Arrange
	repo, _, _ := setupUserRepoTestDB(t)

	// Act
	user, err := repo.Create(context.Background(), "alice", "hash-1")

	// Assert
	require.NoError(t, err)
	assert.NotZero(t, user.ID)
	assert.Equal(t, "alice", user.Username)
	assert.Equal(t, "hash-1", user.PasswordHash)
	assert.Equal(t, 1000, user.Balance)
	assert.False(t, user.CreatedAt.IsZero())
}

func TestUserRepository_GetByUsername_ReturnsFoundUser(t *testing.T) {
	// Arrange
	repo, _, db := setupUserRepoTestDB(t)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "alice", "hash-1", 900)

	// Act
	user, found, err := repo.GetByUsername(context.Background(), "alice")

	// Assert
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, "alice", user.Username)
	assert.Equal(t, "hash-1", user.PasswordHash)
	assert.Equal(t, 900, user.Balance)
	assert.NotZero(t, user.ID)
}

func TestUserRepository_GetByUsername_ReturnsNotFound(t *testing.T) {
	// Arrange
	repo, _, _ := setupUserRepoTestDB(t)

	// Act
	user, found, err := repo.GetByUsername(context.Background(), "missing")

	// Assert
	require.NoError(t, err)
	assert.False(t, found)
	assert.Zero(t, user.ID)
	assert.Equal(t, "", user.Username)
}

func TestUserRepository_GetByID_ReturnsFoundUser(t *testing.T) {
	// Arrange
	repo, _, db := setupUserRepoTestDB(t)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "bob", "hash-2", 700)

	// Act
	user, found, err := repo.GetByID(context.Background(), 1)

	// Assert
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, int64(1), user.ID)
	assert.Equal(t, "bob", user.Username)
	assert.Equal(t, 700, user.Balance)
}

func TestUserRepository_GetByID_ReturnsNotFound(t *testing.T) {
	// Arrange
	repo, _, _ := setupUserRepoTestDB(t)

	// Act
	user, found, err := repo.GetByID(context.Background(), 999)

	// Assert
	require.NoError(t, err)
	assert.False(t, found)
	assert.Zero(t, user.ID)
}

func TestUserRepository_DeductBalance_ReturnsTrueWhenEnoughFunds(t *testing.T) {
	// Arrange
	repo, _, db := setupUserRepoTestDB(t)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "carol", "hash-3", 500)

	// Act
	ok, err := repo.DeductBalance(context.Background(), 1, 200)

	// Assert
	require.NoError(t, err)
	assert.True(t, ok)

	var balance int
	require.NoError(t, db.QueryRow(`SELECT balance FROM users WHERE id = 1`).Scan(&balance))
	assert.Equal(t, 300, balance)
}

func TestUserRepository_DeductBalance_ReturnsFalseWhenInsufficientFunds(t *testing.T) {
	// Arrange
	repo, _, db := setupUserRepoTestDB(t)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "dave", "hash-4", 100)

	// Act
	ok, err := repo.DeductBalance(context.Background(), 1, 200)

	// Assert
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestUserRepository_ChangeBalance_UpdatesBalance(t *testing.T) {
	// Arrange
	repo, _, db := setupUserRepoTestDB(t)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "eve", "hash-5", 150)

	// Act
	err := repo.ChangeBalance(context.Background(), 1, 25)

	// Assert
	require.NoError(t, err)

	var balance int
	require.NoError(t, db.QueryRow(`SELECT balance FROM users WHERE id = 1`).Scan(&balance))
	assert.Equal(t, 175, balance)
}

func TestUserRepository_GetByIDForUpdate_WorksInTransactionContext(t *testing.T) {
	// Arrange
	repo, txManager, db := setupUserRepoTestDB(t)
	testdb.MustExec(t, db, `INSERT INTO users (username, password_hash, balance) VALUES ($1, $2, $3)`, "frank", "hash-6", 222)

	// Act
	err := txManager.WithinTransaction(context.Background(), func(txCtx context.Context) error {
		user, found, getErr := repo.GetByIDForUpdate(txCtx, 1)

		require.NoError(t, getErr)
		assert.True(t, found)
		assert.Equal(t, int64(1), user.ID)
		assert.Equal(t, "frank", user.Username)

		return nil
	})

	// Assert
	require.NoError(t, err)
}
