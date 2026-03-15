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

func TestMerchHandler_BuyItem_ReturnsUnauthorizedWithoutClaims(t *testing.T) {
	t.Parallel()

	// Arrange
	service := handlermocks.NewMockBuyService(t)
	handler := handlers.NewMerchHandler(service)
	req := httpx.WithURLParam(httpx.NewJSONRequest(http.MethodGet, "/api/buy/cap", ""), "item", "cap")
	rr := httptest.NewRecorder()

	// Act
	handler.BuyItem(rr, req)

	// Assert
	assert.Equal(t, http.StatusUnauthorized, rr.Code)
	resp := httpx.DecodeJSON[dto.ErrorResponse](t, rr)
	assert.Equal(t, "unauthorized", resp.Errors)
	service.AssertNotCalled(t, "BuyItem", mock.Anything, mock.Anything, mock.Anything)
}

func TestMerchHandler_BuyItem_ReturnsOK(t *testing.T) {
	t.Parallel()

	// Arrange
	service := handlermocks.NewMockBuyService(t)
	handler := handlers.NewMerchHandler(service)
	parser := &authmw.StaticTokenParser{Claims: &security.Claims{UserID: 3, Username: "bob"}}
	wrapped := authmw.Wrap(http.HandlerFunc(handler.BuyItem), parser)
	req := httpx.WithURLParam(httpx.NewJSONRequest(http.MethodGet, "/api/buy/cap", ""), "item", "cap")
	req.Header.Set("Authorization", "Bearer token")
	rr := httptest.NewRecorder()

	service.EXPECT().BuyItem(mock.Anything, int64(3), "cap").Return(nil)

	// Act
	wrapped.ServeHTTP(rr, req)

	// Assert
	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Empty(t, rr.Body.String())
}

func TestMerchHandler_BuyItem_ReturnsBadRequestForBusinessErrors(t *testing.T) {
	t.Parallel()

	// Arrange
	service := handlermocks.NewMockBuyService(t)
	handler := handlers.NewMerchHandler(service)
	parser := &authmw.StaticTokenParser{Claims: &security.Claims{UserID: 3, Username: "bob"}}
	wrapped := authmw.Wrap(http.HandlerFunc(handler.BuyItem), parser)
	req := httpx.WithURLParam(httpx.NewJSONRequest(http.MethodGet, "/api/buy/cap", ""), "item", "cap")
	req.Header.Set("Authorization", "Bearer token")
	rr := httptest.NewRecorder()

	service.EXPECT().BuyItem(mock.Anything, int64(3), "cap").Return(walletservice.ErrItemNotFound)

	// Act
	wrapped.ServeHTTP(rr, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, rr.Code)
	resp := httpx.DecodeJSON[dto.ErrorResponse](t, rr)
	assert.Equal(t, walletservice.ErrItemNotFound.Error(), resp.Errors)
}

func TestMerchHandler_BuyItem_ReturnsUnauthorizedForUserNotFound(t *testing.T) {
	t.Parallel()

	// Arrange
	service := handlermocks.NewMockBuyService(t)
	handler := handlers.NewMerchHandler(service)
	parser := &authmw.StaticTokenParser{Claims: &security.Claims{UserID: 3, Username: "bob"}}
	wrapped := authmw.Wrap(http.HandlerFunc(handler.BuyItem), parser)
	req := httpx.WithURLParam(httpx.NewJSONRequest(http.MethodGet, "/api/buy/cap", ""), "item", "cap")
	req.Header.Set("Authorization", "Bearer token")
	rr := httptest.NewRecorder()

	service.EXPECT().BuyItem(mock.Anything, int64(3), "cap").Return(walletservice.ErrUserNotFound)

	// Act
	wrapped.ServeHTTP(rr, req)

	// Assert
	assert.Equal(t, http.StatusUnauthorized, rr.Code)
	resp := httpx.DecodeJSON[dto.ErrorResponse](t, rr)
	assert.Equal(t, "unauthorized", resp.Errors)
}

func TestMerchHandler_BuyItem_ReturnsInternalServerError(t *testing.T) {
	t.Parallel()

	// Arrange
	service := handlermocks.NewMockBuyService(t)
	handler := handlers.NewMerchHandler(service)
	parser := &authmw.StaticTokenParser{Claims: &security.Claims{UserID: 3, Username: "bob"}}
	wrapped := authmw.Wrap(http.HandlerFunc(handler.BuyItem), parser)
	req := httpx.WithURLParam(httpx.NewJSONRequest(http.MethodGet, "/api/buy/cap", ""), "item", "cap")
	req.Header.Set("Authorization", "Bearer token")
	rr := httptest.NewRecorder()

	service.EXPECT().BuyItem(mock.Anything, int64(3), "cap").Return(errors.New("db fail"))

	// Act
	wrapped.ServeHTTP(rr, req)

	// Assert
	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	resp := httpx.DecodeJSON[dto.ErrorResponse](t, rr)
	assert.Equal(t, "internal server error", resp.Errors)
}
