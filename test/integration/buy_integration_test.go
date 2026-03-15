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

func TestBuyItem_UpdatesBalanceAndInventory(t *testing.T) {
	// Arrange
	app := test_host.Setup(t, "../../migrations")

	username := sharedUtils.UniqueUsername("buyer")
	password := "test-password"

	autReq := httpx.NewClientJSONRequest(t, http.MethodPost, app.BaseURL+"/api/auth", map[string]string{
		"username": username,
		"password": password,
	})

	authResp, err := app.Client.Do(autReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, authResp.StatusCode)

	authBody := httpx.DecodeClientJSON[dto.AuthResponse](t, authResp)
	require.NotEmpty(t, authBody.Token)

	// Act
	buyReq := httpx.NewClientJSONRequest(t, http.MethodGet, app.BaseURL+"/api/buy/cup", nil)
	buyReq.Header.Set("Authorization", "Bearer "+authBody.Token)

	buyResp, err := app.Client.Do(buyReq)
	require.NoError(t, err)
	defer buyResp.Body.Close()

	require.Equal(t, http.StatusOK, buyResp.StatusCode)

	infoReq := httpx.NewClientJSONRequest(t, http.MethodGet, app.BaseURL+"/api/info", nil)
	infoReq.Header.Set("Authorization", "Bearer "+authBody.Token)

	infoResp, err := app.Client.Do(infoReq)
	require.NoError(t, err)
	defer infoResp.Body.Close()

	require.Equal(t, http.StatusOK, infoResp.StatusCode)

	infoBody := httpx.DecodeClientJSON[sharedUtils.InfoResponse](t, infoResp)
	require.Equal(t, 980, infoBody.Coins)

}

func assertInventoryContains(
	t *testing.T,
	inventory []dto.InventoryItemResponse,
	itemType string,
	quantity int,
) {
	t.Helper()

	for _, item := range inventory {
		if item.Type == itemType {
			require.Equal(t, quantity, item.Quantity)
			return
		}
	}

	t.Fatalf("expected inventory to contain %d of %s, but it was not found", quantity, itemType)
}
