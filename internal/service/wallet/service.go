package wallet

import (
	"context"
	"fmt"

	"github.com/ra4nd0m/merchshop-go/internal/domain"
)

type UserRepository interface {
	GetByID(ctx context.Context, userID int64) (domain.User, bool, error)
}

type PurchaseRepository interface {
	ListByUserID(ctx context.Context, userID int64) ([]domain.InventoryItem, error)
}

type TransferRepository interface {
	ListReceivedByUserID(ctx context.Context, userID int64) ([]domain.ReceivedTransfer, error)
	ListSentByUserID(ctx context.Context, userID int64) ([]domain.SentTransfer, error)
}

type Service struct {
	users     UserRepository
	purchases PurchaseRepository
	transfers TransferRepository
}

func NewService(users UserRepository, purchases PurchaseRepository, transfers TransferRepository) *Service {
	return &Service{
		users:     users,
		purchases: purchases,
		transfers: transfers,
	}
}

func (s *Service) GetInfo(ctx context.Context, userID int64) (domain.WalletInfo, error) {
	user, found, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return domain.WalletInfo{}, fmt.Errorf("get user by id: %w", err)
	}
	if !found {
		return domain.WalletInfo{}, ErrUserNotFound
	}

	inventory, err := s.purchases.ListByUserID(ctx, userID)
	if err != nil {
		return domain.WalletInfo{}, fmt.Errorf("list inventory: %w", err)
	}

	received, err := s.transfers.ListReceivedByUserID(ctx, userID)
	if err != nil {
		return domain.WalletInfo{}, fmt.Errorf("list received transfers: %w", err)
	}

	sent, err := s.transfers.ListSentByUserID(ctx, userID)
	if err != nil {
		return domain.WalletInfo{}, fmt.Errorf("list sent transfers: %w", err)
	}

	return domain.WalletInfo{
		Coins:     user.Balance,
		Inventory: inventory,
		CoinHistory: domain.CoinHistory{
			Received: received,
			Sent:     sent,
		},
	}, nil
}
