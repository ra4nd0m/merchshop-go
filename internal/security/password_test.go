package security_test

import (
	"testing"

	"github.com/ra4nd0m/merchshop-go/internal/security"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestNewPasswordManager_UsesDefaultCostWhenInputIsNonPositive(t *testing.T) {
	t.Parallel()

	// Arrange
	inputCost := 0

	// Act
	manager := security.NewPasswordManager(inputCost)
	hash, hashErr := manager.HashPassword("secret")
	hashCost, costErr := bcrypt.Cost([]byte(hash))

	// Assert
	require.NotNil(t, manager)
	require.NoError(t, hashErr)
	require.NoError(t, costErr)
	assert.Equal(t, bcrypt.DefaultCost, hashCost)
}

func TestNewPasswordManager_UsesProvidedCost(t *testing.T) {
	t.Parallel()

	// Arrange
	inputCost := bcrypt.MinCost

	// Act
	manager := security.NewPasswordManager(inputCost)
	hash, hashErr := manager.HashPassword("secret")
	hashCost, costErr := bcrypt.Cost([]byte(hash))

	// Assert
	require.NotNil(t, manager)
	require.NoError(t, hashErr)
	require.NoError(t, costErr)
	assert.Equal(t, bcrypt.MinCost, hashCost)
}

func TestPasswordManager_HashAndComparePassword_Success(t *testing.T) {
	t.Parallel()

	// Arrange
	manager := security.NewPasswordManager(bcrypt.MinCost)

	// Act
	hash, hashErr := manager.HashPassword("secret")
	compareErr := manager.ComparePassword(hash, "secret")

	// Assert
	require.NoError(t, hashErr)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, "secret", hash)
	require.NoError(t, compareErr)
}

func TestPasswordManager_HashPassword_ReturnsErrorForInvalidCost(t *testing.T) {
	t.Parallel()

	// Arrange
	manager := security.NewPasswordManager(100)

	// Act
	hash, err := manager.HashPassword("secret")

	// Assert
	require.Error(t, err)
	assert.ErrorContains(t, err, "hash password")
	assert.Empty(t, hash)
}

func TestPasswordManager_ComparePassword_ReturnsErrorForWrongPassword(t *testing.T) {
	t.Parallel()

	// Arrange
	manager := security.NewPasswordManager(bcrypt.MinCost)
	hash, err := manager.HashPassword("secret")
	require.NoError(t, err)

	// Act
	compareErr := manager.ComparePassword(hash, "wrong")

	// Assert
	require.Error(t, compareErr)
	assert.ErrorContains(t, compareErr, "compare password")
}

func TestPasswordManager_ComparePassword_ReturnsErrorForInvalidHash(t *testing.T) {
	t.Parallel()

	// Arrange
	manager := security.NewPasswordManager(bcrypt.MinCost)

	// Act
	compareErr := manager.ComparePassword("not-a-bcrypt-hash", "secret")

	// Assert
	require.Error(t, compareErr)
	assert.ErrorContains(t, compareErr, "compare password")
}
