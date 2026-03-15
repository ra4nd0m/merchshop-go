package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/ra4nd0m/merchshop-go/internal/domain"
	"github.com/ra4nd0m/merchshop-go/internal/middleware"
	walletservice "github.com/ra4nd0m/merchshop-go/internal/service/wallet"
)

type BuyService interface {
	BuyItem(ctx context.Context, userID int64, itemName string) error
	GetInfo(ctx context.Context, userID int64) (domain.WalletInfo, error)
}

type MerchHandler struct {
	service BuyService
}

func NewMerchHandler(service BuyService) *MerchHandler {
	return &MerchHandler{
		service: service,
	}
}

func (h *MerchHandler) BuyItem(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())

	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	itemName := chi.URLParam(r, "item")

	err := h.service.BuyItem(r.Context(), claims.UserID, itemName)
	if err != nil {
		switch {
		case errors.Is(err, walletservice.ErrInsufficientFunds),
			errors.Is(err, walletservice.ErrInvalidInput),
			errors.Is(err, walletservice.ErrItemNotFound):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, walletservice.ErrUserNotFound):
			writeError(w, http.StatusUnauthorized, "unauthorized")
		default:
			slog.ErrorContext(
				r.Context(), "failed to buy item:",
				slog.Any("error", err),
				slog.String("path", r.URL.Path),
			)
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	w.WriteHeader(http.StatusOK)
}
