package handlers_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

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

func TestCoinHandler_SendCoin_ReturnsUnauthorizedWithoutClaims(t *testing.T) {
	t.Parallel()

	// Arrange
	service := handlermocks.NewMockCoinService(t)
	handler := handlers.NewCoinHandler(service)
	req := httpx.NewJSONRequest(http.MethodPost, "/api/sendCoin", `{"toUser":"alice","amount":10}`)
	rr := httptest.NewRecorder()

	// Act
	handler.SendCoin(rr, req)

	// Assert
	assert.Equal(t, http.StatusUnauthorized, rr.Code)
	resp := httpx.DecodeJSON[dto.ErrorResponse](t, rr)
	assert.Equal(t, "unauthorized", resp.Errors)
}

func TestCoinHandler_SendCoin_ReturnsBadRequestForInvalidJSON(t *testing.T) {
	t.Parallel()

	// Arrange
	service := handlermocks.NewMockCoinService(t)
	handler := handlers.NewCoinHandler(service)
	parser := &authmw.StaticTokenParser{Claims: &security.Claims{UserID: 1, Username: "bob"}}
	wrapped := authmw.Wrap(http.HandlerFunc(handler.SendCoin), parser)
	req := httpx.NewJSONRequest(http.MethodPost, "/api/sendCoin", `{"toUser":"alice",}`)
	req.Header.Set("Authorization", "Bearer token")
	rr := httptest.NewRecorder()

	// Act
	wrapped.ServeHTTP(rr, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, rr.Code)
	resp := httpx.DecodeJSON[dto.ErrorResponse](t, rr)
	assert.Equal(t, "invalid request body", resp.Errors)
}

func TestCoinHandler_SendCoin_ReturnsOK(t *testing.T) {
	t.Parallel()

	// Arrange
	service := handlermocks.NewMockCoinService(t)
	handler := handlers.NewCoinHandler(service)
	parser := &authmw.StaticTokenParser{Claims: &security.Claims{UserID: 1, Username: "bob"}}
	wrapped := authmw.Wrap(http.HandlerFunc(handler.SendCoin), parser)
	req := httpx.NewJSONRequest(http.MethodPost, "/api/sendCoin", `{"toUser":"alice","amount":10}`)
	req.Header.Set("Authorization", "Bearer token")
	rr := httptest.NewRecorder()

	service.EXPECT().SendCoin(mock.Anything, int64(1), "alice", 10).Return(nil)

	// Act
	wrapped.ServeHTTP(rr, req)

	// Assert
	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Empty(t, rr.Body.String())
}

func TestCoinHandler_SendCoin_ReturnsUnauthorizedForUserNotFound(t *testing.T) {
	t.Parallel()

	// Arrange
	service := handlermocks.NewMockCoinService(t)
	handler := handlers.NewCoinHandler(service)
	parser := &authmw.StaticTokenParser{Claims: &security.Claims{UserID: 1, Username: "bob"}}
	wrapped := authmw.Wrap(http.HandlerFunc(handler.SendCoin), parser)
	req := httpx.NewJSONRequest(http.MethodPost, "/api/sendCoin", `{"toUser":"alice","amount":10}`)
	req.Header.Set("Authorization", "Bearer token")
	rr := httptest.NewRecorder()

	service.EXPECT().SendCoin(mock.Anything, int64(1), "alice", 10).Return(walletservice.ErrUserNotFound)

	// Act
	wrapped.ServeHTTP(rr, req)

	// Assert
	assert.Equal(t, http.StatusUnauthorized, rr.Code)
	resp := httpx.DecodeJSON[dto.ErrorResponse](t, rr)
	assert.Equal(t, "unauthorized", resp.Errors)
}

func TestCoinHandler_SendCoin_ReturnsBadRequestForBusinessErrors(t *testing.T) {
	t.Parallel()

	// Arrange
	service := handlermocks.NewMockCoinService(t)
	handler := handlers.NewCoinHandler(service)
	parser := &authmw.StaticTokenParser{Claims: &security.Claims{UserID: 1, Username: "bob"}}
	wrapped := authmw.Wrap(http.HandlerFunc(handler.SendCoin), parser)
	req := httpx.NewJSONRequest(http.MethodPost, "/api/sendCoin", `{"toUser":"alice","amount":10}`)
	req.Header.Set("Authorization", "Bearer token")
	rr := httptest.NewRecorder()

	service.EXPECT().SendCoin(mock.Anything, int64(1), "alice", 10).Return(walletservice.ErrSelfTransfer)

	// Act
	wrapped.ServeHTTP(rr, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, rr.Code)
	resp := httpx.DecodeJSON[dto.ErrorResponse](t, rr)
	assert.Equal(t, walletservice.ErrSelfTransfer.Error(), resp.Errors)
}

func TestCoinHandler_SendCoin_ReturnsInternalServerError(t *testing.T) {
	t.Parallel()

	// Arrange
	service := handlermocks.NewMockCoinService(t)
	handler := handlers.NewCoinHandler(service)
	parser := &authmw.StaticTokenParser{Claims: &security.Claims{UserID: 1, Username: "bob"}}
	wrapped := authmw.Wrap(http.HandlerFunc(handler.SendCoin), parser)
	req := httpx.NewJSONRequest(http.MethodPost, "/api/sendCoin", `{"toUser":"alice","amount":10}`)
	req.Header.Set("Authorization", "Bearer token")
	rr := httptest.NewRecorder()

	service.EXPECT().SendCoin(mock.Anything, int64(1), "alice", 10).Return(errors.New("db fail"))

	// Act
	wrapped.ServeHTTP(rr, req)

	// Assert
	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	resp := httpx.DecodeJSON[dto.ErrorResponse](t, rr)
	assert.Equal(t, "internal server error", resp.Errors)
}
