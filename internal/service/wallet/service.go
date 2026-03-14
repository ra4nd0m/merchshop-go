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
	GetByUsername(ctx context.Context, username string) (domain.User, bool, error)
	GetByIDForUpdate(ctx context.Context, userID int64) (domain.User, bool, error)
	DeductBalance(ctx context.Context, userID int64, amount int) (bool, error)
	ChangeBalance(ctx context.Context, userID int64, amount int) error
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
	Create(ctx context.Context, senderID, receiverID int64, amount int) error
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
		item, found, err := s.merch.GetByName(txCtx, itemName)
		if err != nil {
			return fmt.Errorf("get merch by name: %w", err)
		}

		if !found {
			return ErrItemNotFound
		}

		ok, err := s.users.DeductBalance(txCtx, userID, item.Price)
		if err != nil {
			return fmt.Errorf("deduct balance: %w", err)
		}
		if !ok {
			_, found, err := s.users.GetByID(txCtx, userID)
			if err != nil {
				return fmt.Errorf("recheck user existence: %w", err)
			}
			if !found {
				return ErrUserNotFound
			}
			return ErrInsufficientFunds
		}
		if err := s.purchases.AddOrIncrement(txCtx, userID, item.ID); err != nil {
			return fmt.Errorf("add purchase: %w", err)
		}
		return nil
	})
}

func (s *Service) SendCoin(ctx context.Context, senderID int64, toUsername string, amount int) error {
	toUsername = strings.TrimSpace(toUsername)

	switch {
	case toUsername == "":
		return fmt.Errorf("%w recipient username is required", ErrInvalidInput)
	case amount <= 0:
		return fmt.Errorf("%w amount must be positive", ErrInvalidInput)
	}

	return s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		receiver, found, err := s.users.GetByUsername(txCtx, toUsername)
		if err != nil {
			return fmt.Errorf("get receiver by username: %w", err)
		}
		if !found {
			return ErrReceiverNotFound
		}

		if receiver.ID == senderID {
			return ErrSelfTransfer
		}

		var sender domain.User
		var lockedReceiver domain.User

		if senderID < receiver.ID {
			sender, found, err = s.users.GetByIDForUpdate(txCtx, senderID)
			if err != nil {
				return fmt.Errorf("lock sender: %w", err)
			}
			if !found {
				return ErrUserNotFound
			}

			lockedReceiver, found, err = s.users.GetByIDForUpdate(txCtx, receiver.ID)
			if err != nil {
				return fmt.Errorf("lock receiver: %w", err)
			}
			if !found {
				return ErrReceiverNotFound
			}
		} else {
			lockedReceiver, found, err = s.users.GetByIDForUpdate(txCtx, receiver.ID)
			if err != nil {
				return fmt.Errorf("lock receiver: %w", err)
			}
			if !found {
				return ErrReceiverNotFound
			}

			sender, found, err = s.users.GetByIDForUpdate(txCtx, senderID)
			if err != nil {
				return fmt.Errorf("lock sender: %w", err)
			}
			if !found {
				return ErrUserNotFound
			}
		}

		if sender.Balance < amount {
			return ErrInsufficientFunds
		}

		if err := s.users.ChangeBalance(txCtx, sender.ID, -amount); err != nil {
			return fmt.Errorf("deduct sender balance: %w", err)
		}

		if err := s.users.ChangeBalance(txCtx, lockedReceiver.ID, amount); err != nil {
			return fmt.Errorf("add receiver balance: %w", err)
		}

		if err := s.transfers.Create(txCtx, sender.ID, lockedReceiver.ID, amount); err != nil {
			return fmt.Errorf("create transfer record: %w", err)
		}

		return nil

	})
}
