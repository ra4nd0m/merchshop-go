package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/ra4nd0m/merchshop-go/internal/dto"
	"github.com/ra4nd0m/merchshop-go/internal/middleware"
	walletservice "github.com/ra4nd0m/merchshop-go/internal/service/wallet"
)

type CoinService interface {
	SendCoin(ctx context.Context, senderID int64, toUsername string, amount int) error
}

type CoinHandler struct {
	service CoinService
}

func NewCoinHandler(service CoinService) *CoinHandler {
	return &CoinHandler{service: service}
}

func (h *CoinHandler) SendCoin(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req dto.SendCoinRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	err := h.service.SendCoin(r.Context(), claims.UserID, req.ToUser, req.Amount)

	if err != nil {
		switch {
		case errors.Is(err, walletservice.ErrUserNotFound):
			writeError(w, http.StatusUnauthorized, "unauthorized")
		case errors.Is(err, walletservice.ErrInvalidInput),
			errors.Is(err, walletservice.ErrInsufficientFunds),
			errors.Is(err, walletservice.ErrSelfTransfer),
			errors.Is(err, walletservice.ErrReceiverNotFound):
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			slog.ErrorContext(
				r.Context(), "failed to send coin:",
				slog.Any("error", err),
				slog.String("path", r.URL.Path),
			)
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	w.WriteHeader(http.StatusOK)
}
