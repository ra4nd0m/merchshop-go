package handlers_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ra4nd0m/merchshop-go/internal/domain"
	"github.com/ra4nd0m/merchshop-go/internal/dto"
	"github.com/ra4nd0m/merchshop-go/internal/handlers"
	"github.com/ra4nd0m/merchshop-go/internal/security"
	walletservice "github.com/ra4nd0m/merchshop-go/internal/service/wallet"
	"github.com/ra4nd0m/merchshop-go/test/helpers/authmw"
	"github.com/ra4nd0m/merchshop-go/test/helpers/httpx"
	handlermocks "github.com/ra4nd0m/merchshop-go/test/mocks/handlers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestInfoHandler_GetInfo_ReturnsUnauthorizedWithoutClaims(t *testing.T) {
	t.Parallel()

	// Arrange
	service := handlermocks.NewMockWalletService(t)
	handler := handlers.NewInfoHandler(service)
	req := httpx.NewJSONRequest(http.MethodGet, "/api/info", "")
	rr := httptest.NewRecorder()

	// Act
	handler.GetInfo(rr, req)

	// Assert
	assert.Equal(t, http.StatusUnauthorized, rr.Code)
	resp := httpx.DecodeJSON[dto.ErrorResponse](t, rr)
	assert.Equal(t, "unauthorized", resp.Errors)
}

func TestInfoHandler_GetInfo_ReturnsWalletInfo(t *testing.T) {
	t.Parallel()

	// Arrange
	service := handlermocks.NewMockWalletService(t)
	handler := handlers.NewInfoHandler(service)
	parser := &authmw.StaticTokenParser{Claims: &security.Claims{UserID: 7, Username: "alice"}}
	wrapped := authmw.Wrap(http.HandlerFunc(handler.GetInfo), parser)
	req := httpx.NewJSONRequest(http.MethodGet, "/api/info", "")
	req.Header.Set("Authorization", "Bearer token")
	rr := httptest.NewRecorder()

	service.EXPECT().
		GetInfo(mock.Anything, int64(7)).
		Return(domain.WalletInfo{
			Coins:     100,
			Inventory: []domain.InventoryItem{{Type: "cap", Quantity: 1}},
			CoinHistory: domain.CoinHistory{
				Received: []domain.ReceivedTransfer{{FromUser: "bob", Amount: 20}},
				Sent:     []domain.SentTransfer{{ToUser: "eve", Amount: 10}},
			},
		}, nil)

	// Act
	wrapped.ServeHTTP(rr, req)

	// Assert
	assert.Equal(t, http.StatusOK, rr.Code)
	resp := httpx.DecodeJSON[dto.InfoResponse](t, rr)
	assert.Equal(t, 100, resp.Coins)
	assert.Equal(t, "cap", resp.Inventory[0].Type)
	assert.Equal(t, 1, resp.Inventory[0].Quantity)
	assert.Equal(t, "bob", resp.CoinHistory.Received[0].FromUser)
	assert.Equal(t, 20, resp.CoinHistory.Received[0].Amount)
	assert.Equal(t, "eve", resp.CoinHistory.Sent[0].ToUser)
	assert.Equal(t, 10, resp.CoinHistory.Sent[0].Amount)
}

func TestInfoHandler_GetInfo_ReturnsUnauthorizedWhenServiceUserNotFound(t *testing.T) {
	t.Parallel()

	// Arrange
	service := handlermocks.NewMockWalletService(t)
	handler := handlers.NewInfoHandler(service)
	parser := &authmw.StaticTokenParser{Claims: &security.Claims{UserID: 7, Username: "alice"}}
	wrapped := authmw.Wrap(http.HandlerFunc(handler.GetInfo), parser)
	req := httpx.NewJSONRequest(http.MethodGet, "/api/info", "")
	req.Header.Set("Authorization", "Bearer token")
	rr := httptest.NewRecorder()

	service.EXPECT().GetInfo(mock.Anything, int64(7)).Return(domain.WalletInfo{}, walletservice.ErrUserNotFound)

	// Act
	wrapped.ServeHTTP(rr, req)

	// Assert
	assert.Equal(t, http.StatusUnauthorized, rr.Code)
	resp := httpx.DecodeJSON[dto.ErrorResponse](t, rr)
	assert.Equal(t, "unauthorized", resp.Errors)
}

func TestInfoHandler_GetInfo_ReturnsInternalServerError(t *testing.T) {
	t.Parallel()

	// Arrange
	service := handlermocks.NewMockWalletService(t)
	handler := handlers.NewInfoHandler(service)
	parser := &authmw.StaticTokenParser{Claims: &security.Claims{UserID: 7, Username: "alice"}}
	wrapped := authmw.Wrap(http.HandlerFunc(handler.GetInfo), parser)
	req := httpx.NewJSONRequest(http.MethodGet, "/api/info", "")
	req.Header.Set("Authorization", "Bearer token")
	rr := httptest.NewRecorder()

	service.EXPECT().GetInfo(mock.Anything, int64(7)).Return(domain.WalletInfo{}, errors.New("db fail"))

	// Act
	wrapped.ServeHTTP(rr, req)

	// Assert
	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	resp := httpx.DecodeJSON[dto.ErrorResponse](t, rr)
	assert.Equal(t, "internal server error", resp.Errors)
}
