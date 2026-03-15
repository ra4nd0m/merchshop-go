package integration_test

import (
	"net/http"
	"testing"

	"github.com/ra4nd0m/merchshop-go/internal/dto"
	"github.com/ra4nd0m/merchshop-go/test/helpers/httpx"
	"github.com/ra4nd0m/merchshop-go/test/helpers/test_host"
	sharedUtils "github.com/ra4nd0m/merchshop-go/test/integration/shared"
	"github.com/stretchr/testify/require"
)

func TestHealth_ReturnsOK(t *testing.T) {
	// Arrange
	app := test_host.Setup(t, "../../migrations")

	// Act
	healthReq := httpx.NewClientJSONRequest(t, http.MethodGet, app.BaseURL+"/health", nil)
	healthResp, err := app.Client.Do(healthReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, healthResp.StatusCode)

	healthBody := httpx.DecodeClientJSON[map[string]string](t, healthResp)
	require.Equal(t, "ok", healthBody["status"])
}

func TestAuth_ReturnsToken(t *testing.T) {
	// Arrange
	app := test_host.Setup(t, "../../migrations")

	username := sharedUtils.UniqueUsername("auth_user")
	password := "test-password"

	// Act
	authReq := httpx.NewClientJSONRequest(t, http.MethodPost, app.BaseURL+"/api/auth", map[string]string{
		"username": username,
		"password": password,
	})
	authResp, err := app.Client.Do(authReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, authResp.StatusCode)

	authBody := httpx.DecodeClientJSON[dto.AuthResponse](t, authResp)
	require.NotEmpty(t, authBody.Token)
}

func TestInfo_ReturnsUnauthorizedWithoutToken(t *testing.T) {
	// Arrange
	app := test_host.Setup(t, "../../migrations")

	// Act
	infoReq := httpx.NewClientJSONRequest(t, http.MethodGet, app.BaseURL+"/api/info", nil)
	infoResp, err := app.Client.Do(infoReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, infoResp.StatusCode)

	infoErrBody := httpx.DecodeClientJSON[dto.ErrorResponse](t, infoResp)
	require.Equal(t, "unauthorized", infoErrBody.Errors)
}

func TestInfo_ReturnsInitialStateForNewUser(t *testing.T) {
	// Arrange
	app := test_host.Setup(t, "../../migrations")

	username := sharedUtils.UniqueUsername("info_user")
	password := "test-password"

	authReq := httpx.NewClientJSONRequest(t, http.MethodPost, app.BaseURL+"/api/auth", map[string]string{
		"username": username,
		"password": password,
	})
	authResp, err := app.Client.Do(authReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, authResp.StatusCode)

	authBody := httpx.DecodeClientJSON[dto.AuthResponse](t, authResp)
	require.NotEmpty(t, authBody.Token)

	// Act
	infoReq := httpx.NewClientJSONRequest(t, http.MethodGet, app.BaseURL+"/api/info", nil)
	infoReq.Header.Set("Authorization", "Bearer "+authBody.Token)

	infoResp, err := app.Client.Do(infoReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, infoResp.StatusCode)

	infoBody := httpx.DecodeClientJSON[dto.InfoResponse](t, infoResp)
	require.Equal(t, 1000, infoBody.Coins)
	require.Len(t, infoBody.Inventory, 0)
	require.Len(t, infoBody.CoinHistory.Received, 0)
	require.Len(t, infoBody.CoinHistory.Sent, 0)
}
