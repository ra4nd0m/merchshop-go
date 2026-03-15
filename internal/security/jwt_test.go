package security_test

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/ra4nd0m/merchshop-go/internal/security"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTokenManager_GenerateAndParseTokenRoundTrip(t *testing.T) {
	t.Parallel()

	// Arrange
	manager := security.NewTokenManager("top-secret", 15*time.Minute)

	// Act
	tokenStr, genErr := manager.GenerateToken(10, "bob")
	claims, parseErr := manager.ParseToken(tokenStr)

	// Assert
	require.NoError(t, genErr)
	require.NoError(t, parseErr)
	require.NotNil(t, claims)
	assert.Equal(t, int64(10), claims.UserID)
	assert.Equal(t, "bob", claims.Username)
	assert.Equal(t, "bob", claims.Subject)
	assert.Equal(t, "merchshop-go", claims.Issuer)
}

func TestTokenManager_GenerateAndParseToken_RoundTrip(t *testing.T) {
	t.Parallel()

	// Arrange
	manager := security.NewTokenManager("top-secret", 30*time.Minute)

	// Act
	tokenStr, genErr := manager.GenerateToken(42, "alice")
	claims, parseErr := manager.ParseToken(tokenStr)

	// Assert
	require.NoError(t, genErr)
	require.NoError(t, parseErr)
	require.NotNil(t, claims)
	assert.Equal(t, int64(42), claims.UserID)
	assert.Equal(t, "alice", claims.Username)
	assert.Equal(t, "alice", claims.Subject)
	assert.Equal(t, "merchshop-go", claims.Issuer)
	require.NotNil(t, claims.IssuedAt)
	require.NotNil(t, claims.ExpiresAt)
	assert.True(t, claims.ExpiresAt.Time.After(claims.IssuedAt.Time))
}

func TestTokenManager_ParseToken_ReturnsErrorForMalformedToken(t *testing.T) {
	t.Parallel()

	// Arrange
	manager := security.NewTokenManager("top-secret", 30*time.Minute)

	// Act
	claims, err := manager.ParseToken("not-a-jwt")

	// Assert
	require.Error(t, err)
	assert.ErrorContains(t, err, "parse token")
	assert.Nil(t, claims)
}

func TestTokenManager_ParseToken_ReturnsErrorForWrongSecret(t *testing.T) {
	t.Parallel()

	// Arrange
	issuer := security.NewTokenManager("top-secret", 30*time.Minute)
	parser := security.NewTokenManager("different-secret", 30*time.Minute)
	tokenStr, err := issuer.GenerateToken(1, "bob")
	require.NoError(t, err)

	// Act
	claims, parseErr := parser.ParseToken(tokenStr)

	// Assert
	require.Error(t, parseErr)
	assert.ErrorContains(t, parseErr, "parse token")
	assert.Nil(t, claims)
}

func TestTokenManager_ParseToken_ReturnsErrorForUnexpectedSigningMethod(t *testing.T) {
	t.Parallel()

	// Arrange
	manager := security.NewTokenManager("top-secret", 30*time.Minute)
	claims := &security.Claims{
		UserID:   1,
		Username: "alice",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "alice",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * time.Minute)),
			Issuer:    "merchshop-go",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS512, claims)
	tokenStr, err := token.SignedString([]byte("top-secret"))
	require.NoError(t, err)

	// Act
	parsedClaims, parseErr := manager.ParseToken(tokenStr)

	// Assert
	require.Error(t, parseErr)
	assert.ErrorContains(t, parseErr, "unexpected signing method")
	assert.Nil(t, parsedClaims)
}

func TestTokenManager_ParseToken_ReturnsErrorForExpiredToken(t *testing.T) {
	t.Parallel()

	// Arrange
	manager := security.NewTokenManager("top-secret", 30*time.Minute)
	expiredClaims := &security.Claims{
		UserID:   1,
		Username: "alice",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "alice",
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
			Issuer:    "merchshop-go",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, expiredClaims)
	tokenStr, err := token.SignedString([]byte("top-secret"))
	require.NoError(t, err)

	// Act
	claims, parseErr := manager.ParseToken(tokenStr)

	// Assert
	require.Error(t, parseErr)
	assert.ErrorContains(t, parseErr, "parse token")
	assert.Nil(t, claims)
}
