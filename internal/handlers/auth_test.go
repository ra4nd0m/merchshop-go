package handlers_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ra4nd0m/merchshop-go/internal/dto"
	"github.com/ra4nd0m/merchshop-go/internal/handlers"
	authservice "github.com/ra4nd0m/merchshop-go/internal/service/auth"
	"github.com/ra4nd0m/merchshop-go/test/helpers/httpx"
	handlermocks "github.com/ra4nd0m/merchshop-go/test/mocks/handlers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestAuthHandler_Authenticate_ReturnsToken(t *testing.T) {
	t.Parallel()

	// Arrange
	service := handlermocks.NewMockAuthService(t)
	handler := handlers.NewAuthHandler(service)
	req := httpx.NewJSONRequest(http.MethodPost, "/api/auth", `{"username":"alice","password":"secret"}`)
	rr := httptest.NewRecorder()

	service.EXPECT().Authenticate(mock.Anything, "alice", "secret").Return("jwt-token", nil)

	// Act
	handler.Authenticate(rr, req)

	// Assert
	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))
	resp := httpx.DecodeJSON[dto.AuthResponse](t, rr)
	assert.Equal(t, "jwt-token", resp.Token)
}

func TestAuthHandler_Authenticate_ReturnsBadRequestForInvalidJSON(t *testing.T) {
	t.Parallel()

	// Arrange
	service := handlermocks.NewMockAuthService(t)
	handler := handlers.NewAuthHandler(service)
	req := httpx.NewJSONRequest(http.MethodPost, "/api/auth", `{"username":"alice",}`)
	rr := httptest.NewRecorder()

	// Act
	handler.Authenticate(rr, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, rr.Code)
	resp := httpx.DecodeJSON[dto.ErrorResponse](t, rr)
	assert.Equal(t, "invalid request body", resp.Errors)
}

func TestAuthHandler_Authenticate_ReturnsBadRequestForUnknownJSONField(t *testing.T) {
	t.Parallel()

	// Arrange
	service := handlermocks.NewMockAuthService(t)
	handler := handlers.NewAuthHandler(service)
	req := httpx.NewJSONRequest(http.MethodPost, "/api/auth", `{"username":"alice","password":"secret","extra":"x"}`)
	rr := httptest.NewRecorder()

	// Act
	handler.Authenticate(rr, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, rr.Code)
	resp := httpx.DecodeJSON[dto.ErrorResponse](t, rr)
	assert.Equal(t, "invalid request body", resp.Errors)
}

func TestAuthHandler_Authenticate_ReturnsBadRequestForInvalidInput(t *testing.T) {
	t.Parallel()

	// Arrange
	service := handlermocks.NewMockAuthService(t)
	handler := handlers.NewAuthHandler(service)
	req := httpx.NewJSONRequest(http.MethodPost, "/api/auth", `{"username":"","password":"secret"}`)
	rr := httptest.NewRecorder()
	serviceErr := fmt.Errorf("%w: username is required", authservice.ErrInvalidInput)

	service.EXPECT().Authenticate(mock.Anything, "", "secret").Return("", serviceErr)

	// Act
	handler.Authenticate(rr, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, rr.Code)
	resp := httpx.DecodeJSON[dto.ErrorResponse](t, rr)
	assert.Equal(t, serviceErr.Error(), resp.Errors)
}

func TestAuthHandler_Authenticate_ReturnsUnauthorizedForInvalidCredentials(t *testing.T) {
	t.Parallel()

	// Arrange
	service := handlermocks.NewMockAuthService(t)
	handler := handlers.NewAuthHandler(service)
	req := httpx.NewJSONRequest(http.MethodPost, "/api/auth", `{"username":"alice","password":"wrong"}`)
	rr := httptest.NewRecorder()

	service.EXPECT().Authenticate(mock.Anything, "alice", "wrong").Return("", authservice.ErrInvalidCredentials)

	// Act
	handler.Authenticate(rr, req)

	// Assert
	assert.Equal(t, http.StatusUnauthorized, rr.Code)
	resp := httpx.DecodeJSON[dto.ErrorResponse](t, rr)
	assert.Equal(t, "invalid username or password", resp.Errors)
}

func TestAuthHandler_Authenticate_ReturnsInternalServerError(t *testing.T) {
	t.Parallel()

	// Arrange
	service := handlermocks.NewMockAuthService(t)
	handler := handlers.NewAuthHandler(service)
	req := httpx.NewJSONRequest(http.MethodPost, "/api/auth", `{"username":"alice","password":"secret"}`)
	rr := httptest.NewRecorder()

	service.EXPECT().Authenticate(mock.Anything, "alice", "secret").Return("", errors.New("db failure"))

	// Act
	handler.Authenticate(rr, req)

	// Assert
	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	resp := httpx.DecodeJSON[dto.ErrorResponse](t, rr)
	require.Equal(t, "internal server error", resp.Errors)
}
