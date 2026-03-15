package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/ra4nd0m/merchshop-go/internal/domain"
	"github.com/ra4nd0m/merchshop-go/internal/dto"
	"github.com/ra4nd0m/merchshop-go/internal/middleware"
	walletservice "github.com/ra4nd0m/merchshop-go/internal/service/wallet"
)

type WalletService interface {
	GetInfo(ctx context.Context, userID int64) (domain.WalletInfo, error)
}

type InfoHandler struct {
	service WalletService
}

func NewInfoHandler(service WalletService) *InfoHandler {
	return &InfoHandler{
		service: service,
	}
}

func (h *InfoHandler) GetInfo(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	info, err := h.service.GetInfo(r.Context(), claims.UserID)
	if err != nil {
		switch {
		case errors.Is(err, walletservice.ErrUserNotFound):
			writeError(w, http.StatusUnauthorized, "unauthorized")
		default:
			slog.ErrorContext(
				r.Context(), "failed to get wallet info:",
				slog.Any("error", err),
				slog.String("path", r.URL.Path),
			)
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusOK, mapInfoResponse(info))
}

func mapInfoResponse(info domain.WalletInfo) dto.InfoResponse {
	inventory := make([]dto.InventoryItemResponse, 0, len(info.Inventory))
	for _, item := range info.Inventory {
		inventory = append(inventory, dto.InventoryItemResponse{
			Type:     item.Type,
			Quantity: item.Quantity,
		})
	}

	received := make([]dto.ReceivedTransferResponse, 0, len(info.CoinHistory.Received))
	for _, item := range info.CoinHistory.Received {
		received = append(received, dto.ReceivedTransferResponse{
			FromUser: item.FromUser,
			Amount:   item.Amount,
		})
	}

	sent := make([]dto.SentTransferResponse, 0, len(info.CoinHistory.Sent))
	for _, item := range info.CoinHistory.Sent {
		sent = append(sent, dto.SentTransferResponse{
			ToUser: item.ToUser,
			Amount: item.Amount,
		})
	}

	return dto.InfoResponse{
		Coins:     info.Coins,
		Inventory: inventory,
		CoinHistory: dto.CoinHistoryResponse{
			Received: received,
			Sent:     sent,
		},
	}
}
