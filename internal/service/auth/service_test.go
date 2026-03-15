package auth

import (
	"context"
	"errors"
	"testing"
	"unicode/utf8"

	"github.com/ra4nd0m/merchshop-go/internal/domain"
	authmocks "github.com/ra4nd0m/merchshop-go/test/mocks/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewService(t *testing.T) {
	t.Parallel()

	// Arrange
	users := authmocks.NewMockUserRepository(t)
	passwords := authmocks.NewMockPasswordManager(t)
	tokens := authmocks.NewMockTokenManager(t)

	// Act
	service := NewService(users, passwords, tokens)

	// Assert
	require.NotNil(t, service)
	assert.Same(t, users, service.users)
	assert.Same(t, passwords, service.passwords)
	assert.Same(t, tokens, service.tokens)
}

func TestAuthenticate_CreatesNewUserAndReturnsToken(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	users := authmocks.NewMockUserRepository(t)
	passwords := authmocks.NewMockPasswordManager(t)
	tokens := authmocks.NewMockTokenManager(t)
	service := NewService(users, passwords, tokens)

	users.EXPECT().
		GetByUsername(ctx, "alice").
		Return(domain.User{}, false, nil)
	passwords.EXPECT().
		HashPassword("secret").
		Return("hashed-secret", nil)
	users.EXPECT().
		Create(ctx, "alice", "hashed-secret").
		Return(domain.User{ID: 42, Username: "alice"}, nil)
	tokens.EXPECT().
		GenerateToken(int64(42), "alice").
		Return("jwt-token", nil)

	// Act
	token, err := service.Authenticate(ctx, "  alice  ", "secret")

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "jwt-token", token)
}

func TestAuthenticate_ReturnsTokenForExistingUser(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	users := authmocks.NewMockUserRepository(t)
	passwords := authmocks.NewMockPasswordManager(t)
	tokens := authmocks.NewMockTokenManager(t)
	service := NewService(users, passwords, tokens)

	users.EXPECT().
		GetByUsername(ctx, "bob").
		Return(domain.User{ID: 7, Username: "bob", PasswordHash: "stored-hash"}, true, nil)
	passwords.EXPECT().
		ComparePassword("stored-hash", "correct-horse").
		Return(nil)
	tokens.EXPECT().
		GenerateToken(int64(7), "bob").
		Return("existing-user-token", nil)

	// Act
	token, err := service.Authenticate(ctx, "bob", "correct-horse")

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "existing-user-token", token)
}

func TestAuthenticate_ReturnsErrorWhenUsernameIsEmpty(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	service := NewService(
		authmocks.NewMockUserRepository(t),
		authmocks.NewMockPasswordManager(t),
		authmocks.NewMockTokenManager(t),
	)

	// Act
	token, err := service.Authenticate(ctx, "   ", "secret")

	// Assert
	require.ErrorIs(t, err, ErrInvalidInput)
	assert.ErrorContains(t, err, "username is required")
	assert.Empty(t, token)
}

func TestAuthenticate_ReturnsErrorWhenPasswordIsEmpty(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	service := NewService(
		authmocks.NewMockUserRepository(t),
		authmocks.NewMockPasswordManager(t),
		authmocks.NewMockTokenManager(t),
	)

	// Act
	token, err := service.Authenticate(ctx, "alice", "")

	// Assert
	require.ErrorIs(t, err, ErrInvalidInput)
	assert.ErrorContains(t, err, "password is required")
	assert.Empty(t, token)
}

func TestAuthenticate_ReturnsErrorWhenUsernameIsTooLong(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	service := NewService(
		authmocks.NewMockUserRepository(t),
		authmocks.NewMockPasswordManager(t),
		authmocks.NewMockTokenManager(t),
	)
	username := string(make([]rune, 65))
	usernameRunes := []rune(username)
	for i := range usernameRunes {
		usernameRunes[i] = 'a'
	}
	username = string(usernameRunes)
	require.Greater(t, utf8.RuneCountInString(username), 64)

	// Act
	token, err := service.Authenticate(ctx, username, "secret")

	// Assert
	require.ErrorIs(t, err, ErrInvalidInput)
	assert.ErrorContains(t, err, "username is too long")
	assert.Empty(t, token)
}

func TestAuthenticate_ReturnsErrorWhenPasswordIsTooLong(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	service := NewService(
		authmocks.NewMockUserRepository(t),
		authmocks.NewMockPasswordManager(t),
		authmocks.NewMockTokenManager(t),
	)
	password := string(make([]byte, 73))

	// Act
	token, err := service.Authenticate(ctx, "alice", password)

	// Assert
	require.ErrorIs(t, err, ErrInvalidInput)
	assert.ErrorContains(t, err, "password is too long")
	assert.Empty(t, token)
}

func TestAuthenticate_ReturnsWrappedErrorWhenGetByUsernameFails(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	users := authmocks.NewMockUserRepository(t)
	passwords := authmocks.NewMockPasswordManager(t)
	tokens := authmocks.NewMockTokenManager(t)
	service := NewService(users, passwords, tokens)
	getErr := errors.New("database unavailable")

	users.EXPECT().
		GetByUsername(ctx, "alice").
		Return(domain.User{}, false, getErr)

	// Act
	token, err := service.Authenticate(ctx, "alice", "secret")

	// Assert
	require.ErrorIs(t, err, getErr)
	assert.ErrorContains(t, err, "get user by username")
	assert.Empty(t, token)
}

func TestAuthenticate_ReturnsWrappedErrorWhenHashPasswordFails(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	users := authmocks.NewMockUserRepository(t)
	passwords := authmocks.NewMockPasswordManager(t)
	tokens := authmocks.NewMockTokenManager(t)
	service := NewService(users, passwords, tokens)
	hashErr := errors.New("hash failed")

	users.EXPECT().
		GetByUsername(ctx, "alice").
		Return(domain.User{}, false, nil)
	passwords.EXPECT().
		HashPassword("secret").
		Return("", hashErr)

	// Act
	token, err := service.Authenticate(ctx, "alice", "secret")

	// Assert
	require.ErrorIs(t, err, hashErr)
	assert.ErrorContains(t, err, "hash password")
	assert.Empty(t, token)
}

func TestAuthenticate_ReturnsWrappedErrorWhenCreateFails(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	users := authmocks.NewMockUserRepository(t)
	passwords := authmocks.NewMockPasswordManager(t)
	tokens := authmocks.NewMockTokenManager(t)
	service := NewService(users, passwords, tokens)
	createErr := errors.New("insert failed")

	users.EXPECT().
		GetByUsername(ctx, "alice").
		Return(domain.User{}, false, nil)
	passwords.EXPECT().
		HashPassword("secret").
		Return("hashed-secret", nil)
	users.EXPECT().
		Create(ctx, "alice", "hashed-secret").
		Return(domain.User{}, createErr)

	// Act
	token, err := service.Authenticate(ctx, "alice", "secret")

	// Assert
	require.ErrorIs(t, err, createErr)
	assert.ErrorContains(t, err, "create user")
	assert.Empty(t, token)
}

func TestAuthenticate_ReturnsInvalidCredentialsWhenPasswordDoesNotMatch(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	users := authmocks.NewMockUserRepository(t)
	passwords := authmocks.NewMockPasswordManager(t)
	tokens := authmocks.NewMockTokenManager(t)
	service := NewService(users, passwords, tokens)

	users.EXPECT().
		GetByUsername(ctx, "carol").
		Return(domain.User{ID: 9, Username: "carol", PasswordHash: "stored-hash"}, true, nil)
	passwords.EXPECT().
		ComparePassword("stored-hash", "wrong-password").
		Return(assert.AnError)

	// Act
	token, err := service.Authenticate(ctx, "carol", "wrong-password")

	// Assert
	require.ErrorIs(t, err, ErrInvalidCredentials)
	assert.Empty(t, token)
}

func TestAuthenticate_ReturnsWrappedErrorWhenGenerateTokenFails(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	users := authmocks.NewMockUserRepository(t)
	passwords := authmocks.NewMockPasswordManager(t)
	tokens := authmocks.NewMockTokenManager(t)
	service := NewService(users, passwords, tokens)
	tokenErr := errors.New("token generation failed")

	users.EXPECT().
		GetByUsername(ctx, "bob").
		Return(domain.User{ID: 7, Username: "bob", PasswordHash: "stored-hash"}, true, nil)
	passwords.EXPECT().
		ComparePassword("stored-hash", "correct-horse").
		Return(nil)
	tokens.EXPECT().
		GenerateToken(int64(7), "bob").
		Return("", tokenErr)

	// Act
	token, err := service.Authenticate(ctx, "bob", "correct-horse")

	// Assert
	require.ErrorIs(t, err, tokenErr)
	assert.ErrorContains(t, err, "generate token")
	assert.Empty(t, token)
}
