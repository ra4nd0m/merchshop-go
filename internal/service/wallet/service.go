package wallet

import (
	"context"
	"fmt"
	"strings"

	"github.com/ra4nd0m/merchshop-go/internal/domain"
)

type TxManager interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type UserRepository interface {
	GetByID(ctx context.Context, userID int64) (domain.User, bool, error)
	DeductBalance(ctx context.Context, userID int64, amount int) (bool, error)
}

type MerchRepository interface {
	GetByName(ctx context.Context, name string) (domain.MerchItem, bool, error)
}

type PurchaseRepository interface {
	ListByUserID(ctx context.Context, userID int64) ([]domain.InventoryItem, error)
	AddOrIncrement(ctx context.Context, userID, merchItemID int64) error
}

type TransferRepository interface {
	ListReceivedByUserID(ctx context.Context, userID int64) ([]domain.ReceivedTransfer, error)
	ListSentByUserID(ctx context.Context, userID int64) ([]domain.SentTransfer, error)
}

type Service struct {
	txManager TxManager
	users     UserRepository
	merch     MerchRepository
	purchases PurchaseRepository
	transfers TransferRepository
}

func NewService(
	txManager TxManager,
	users UserRepository,
	merch MerchRepository,
	purchases PurchaseRepository,
	transfers TransferRepository,
) *Service {
	return &Service{
		txManager: txManager,
		users:     users,
		merch:     merch,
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

func (s *Service) BuyItem(ctx context.Context, userID int64, itemName string) error {
	itemName = strings.TrimSpace(itemName)
	if itemName == "" {
		return fmt.Errorf("%w item is required", ErrInvalidInput)
	}

	return s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		item, found, err := s.merch.GetByName(ctx, itemName)
		if err != nil {
			return fmt.Errorf("get merch by name: %w", err)
		}

		if !found {
			return ErrItemNotFound
		}

		ok, err := s.users.DeductBalance(ctx, userID, item.Price)
		if err != nil {
			return fmt.Errorf("deduct balance: %w", err)
		}
		if !ok {
			_, found, err := s.users.GetByID(ctx, userID)
			if err != nil {
				return fmt.Errorf("recheck user existence: %w", err)
			}
			if !found {
				return ErrUserNotFound
			}
			return ErrInsufficientFunds
		}
		if err := s.purchases.AddOrIncrement(ctx, userID, item.ID); err != nil {
			return fmt.Errorf("add purchase: %w", err)
		}
		return nil
	})
}
