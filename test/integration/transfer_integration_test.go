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

func TestSendCoin_UpdatesBalancesAndHistoryForSenderAndReceiver(t *testing.T) {
	// Arrange
	app := test_host.Setup(t, "../../migrations")

	senderUsername := sharedUtils.UniqueUsername("sender")
	receiverUsername := sharedUtils.UniqueUsername("receiver")
	password := "test-password"

	senderAuthReq := httpx.NewClientJSONRequest(t, http.MethodPost, app.BaseURL+"/api/auth", map[string]string{
		"username": senderUsername,
		"password": password,
	})

	senderAuthResp, err := app.Client.Do(senderAuthReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, senderAuthResp.StatusCode)

	senderAuthBody := httpx.DecodeClientJSON[dto.AuthResponse](t, senderAuthResp)
	require.NotEmpty(t, senderAuthBody.Token)

	receiverAuthReq := httpx.NewClientJSONRequest(t, http.MethodPost, app.BaseURL+"/api/auth", map[string]string{
		"username": receiverUsername,
		"password": password,
	})

	receiverAuthResp, err := app.Client.Do(receiverAuthReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, receiverAuthResp.StatusCode)

	receiverAuthBody := httpx.DecodeClientJSON[dto.AuthResponse](t, receiverAuthResp)
	require.NotEmpty(t, receiverAuthBody.Token)

	// Act
	sendReq := httpx.NewClientJSONRequest(t, http.MethodPost, app.BaseURL+"/api/sendCoin", dto.SendCoinRequest{
		ToUser: receiverUsername,
		Amount: 150,
	})
	sendReq.Header.Set("Authorization", "Bearer "+senderAuthBody.Token)

	sendResp, err := app.Client.Do(sendReq)
	require.NoError(t, err)
	defer func() {
		require.NoError(t, sendResp.Body.Close())
	}()

	require.Equal(t, http.StatusOK, sendResp.StatusCode)

	senderInfoReq := httpx.NewClientJSONRequest(t, http.MethodGet, app.BaseURL+"/api/info", nil)
	senderInfoReq.Header.Set("Authorization", "Bearer "+senderAuthBody.Token)

	senderInfoResp, err := app.Client.Do(senderInfoReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, senderInfoResp.StatusCode)

	senderInfoBody := httpx.DecodeClientJSON[sharedUtils.InfoResponse](t, senderInfoResp)
	require.Equal(t, 850, senderInfoBody.Coins)
	require.Len(t, senderInfoBody.CoinHistory.Received, 0)
	require.Len(t, senderInfoBody.CoinHistory.Sent, 1)
	require.Equal(t, receiverUsername, senderInfoBody.CoinHistory.Sent[0].ToUser)
	require.Equal(t, 150, senderInfoBody.CoinHistory.Sent[0].Amount)

	receiverInfoReq := httpx.NewClientJSONRequest(t, http.MethodGet, app.BaseURL+"/api/info", nil)
	receiverInfoReq.Header.Set("Authorization", "Bearer "+receiverAuthBody.Token)

	receiverInfoResp, err := app.Client.Do(receiverInfoReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, receiverInfoResp.StatusCode)

	receiverInfoBody := httpx.DecodeClientJSON[sharedUtils.InfoResponse](t, receiverInfoResp)
	require.Equal(t, 1150, receiverInfoBody.Coins)
	require.Len(t, receiverInfoBody.CoinHistory.Sent, 0)
	require.Len(t, receiverInfoBody.CoinHistory.Received, 1)
	require.Equal(t, senderUsername, receiverInfoBody.CoinHistory.Received[0].FromUser)
	require.Equal(t, 150, receiverInfoBody.CoinHistory.Received[0].Amount)
}
