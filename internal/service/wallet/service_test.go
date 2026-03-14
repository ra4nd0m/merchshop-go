package wallet

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/ra4nd0m/merchshop-go/internal/domain"
)

type fakeTxManager struct {
	withinTransactionFn func(ctx context.Context, fn func(ctx context.Context) error) error
}

func (f *fakeTxManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	if f.withinTransactionFn != nil {
		return f.withinTransactionFn(ctx, fn)
	}
	return fn(ctx)
}

type balanceChange struct {
	userID int64
	amount int
}

type fakeUserRepository struct {
	getByIDFn          func(ctx context.Context, userID int64) (domain.User, bool, error)
	getByUsernameFn    func(ctx context.Context, username string) (domain.User, bool, error)
	getByIDForUpdateFn func(ctx context.Context, userID int64) (domain.User, bool, error)
	deductBalanceFn    func(ctx context.Context, userID int64, amount int) (bool, error)
	changeBalanceFn    func(ctx context.Context, userID int64, amount int) error

	lockedIDs      []int64
	balanceChanges []balanceChange
}

func (f *fakeUserRepository) GetByID(ctx context.Context, userID int64) (domain.User, bool, error) {
	if f.getByIDFn != nil {
		return f.getByIDFn(ctx, userID)
	}
	return domain.User{}, false, nil
}

func (f *fakeUserRepository) GetByUsername(ctx context.Context, username string) (domain.User, bool, error) {
	if f.getByUsernameFn != nil {
		return f.getByUsernameFn(ctx, username)
	}
	return domain.User{}, false, nil
}

func (f *fakeUserRepository) GetByIDForUpdate(ctx context.Context, userID int64) (domain.User, bool, error) {
	f.lockedIDs = append(f.lockedIDs, userID)
	if f.getByIDForUpdateFn != nil {
		return f.getByIDForUpdateFn(ctx, userID)
	}
	return domain.User{}, false, nil
}

func (f *fakeUserRepository) DeductBalance(ctx context.Context, userID int64, amount int) (bool, error) {
	if f.deductBalanceFn != nil {
		return f.deductBalanceFn(ctx, userID, amount)
	}
	return false, nil
}

func (f *fakeUserRepository) ChangeBalance(ctx context.Context, userID int64, amount int) error {
	f.balanceChanges = append(f.balanceChanges, balanceChange{userID: userID, amount: amount})
	if f.changeBalanceFn != nil {
		return f.changeBalanceFn(ctx, userID, amount)
	}
	return nil
}

type fakeMerchRepository struct {
	getByNameFn func(ctx context.Context, name string) (domain.MerchItem, bool, error)
}

func (f *fakeMerchRepository) GetByName(ctx context.Context, name string) (domain.MerchItem, bool, error) {
	if f.getByNameFn != nil {
		return f.getByNameFn(ctx, name)
	}
	return domain.MerchItem{}, false, nil
}

type fakePurchaseRepository struct {
	listByUserIDFn   func(ctx context.Context, userID int64) ([]domain.InventoryItem, error)
	addOrIncrementFn func(ctx context.Context, userID, merchItemID int64) error

	addOrIncrementCalls [][2]int64
}

func (f *fakePurchaseRepository) ListByUserID(ctx context.Context, userID int64) ([]domain.InventoryItem, error) {
	if f.listByUserIDFn != nil {
		return f.listByUserIDFn(ctx, userID)
	}
	return nil, nil
}

func (f *fakePurchaseRepository) AddOrIncrement(ctx context.Context, userID, merchItemID int64) error {
	f.addOrIncrementCalls = append(f.addOrIncrementCalls, [2]int64{userID, merchItemID})
	if f.addOrIncrementFn != nil {
		return f.addOrIncrementFn(ctx, userID, merchItemID)
	}
	return nil
}

type transferCreateCall struct {
	senderID   int64
	receiverID int64
	amount     int
}

type fakeTransferRepository struct {
	listReceivedByUserIDFn func(ctx context.Context, userID int64) ([]domain.ReceivedTransfer, error)
	listSentByUserIDFn     func(ctx context.Context, userID int64) ([]domain.SentTransfer, error)
	createFn               func(ctx context.Context, senderID, receiverID int64, amount int) error

	createCalls []transferCreateCall
}

func (f *fakeTransferRepository) ListReceivedByUserID(ctx context.Context, userID int64) ([]domain.ReceivedTransfer, error) {
	if f.listReceivedByUserIDFn != nil {
		return f.listReceivedByUserIDFn(ctx, userID)
	}
	return nil, nil
}

func (f *fakeTransferRepository) ListSentByUserID(ctx context.Context, userID int64) ([]domain.SentTransfer, error) {
	if f.listSentByUserIDFn != nil {
		return f.listSentByUserIDFn(ctx, userID)
	}
	return nil, nil
}

func (f *fakeTransferRepository) Create(ctx context.Context, senderID, receiverID int64, amount int) error {
	f.createCalls = append(f.createCalls, transferCreateCall{senderID: senderID, receiverID: receiverID, amount: amount})
	if f.createFn != nil {
		return f.createFn(ctx, senderID, receiverID, amount)
	}
	return nil
}

func TestService_GetInfo_Success(t *testing.T) {
	tx := &fakeTxManager{}
	users := &fakeUserRepository{
		getByIDFn: func(ctx context.Context, userID int64) (domain.User, bool, error) {
			return domain.User{ID: userID, Balance: 900}, true, nil
		},
	}
	merch := &fakeMerchRepository{}
	purchases := &fakePurchaseRepository{
		listByUserIDFn: func(ctx context.Context, userID int64) ([]domain.InventoryItem, error) {
			return []domain.InventoryItem{{Type: "pen", Quantity: 2}}, nil
		},
	}
	transfers := &fakeTransferRepository{
		listReceivedByUserIDFn: func(ctx context.Context, userID int64) ([]domain.ReceivedTransfer, error) {
			return []domain.ReceivedTransfer{{FromUser: "bob", Amount: 7}}, nil
		},
		listSentByUserIDFn: func(ctx context.Context, userID int64) ([]domain.SentTransfer, error) {
			return []domain.SentTransfer{{ToUser: "kate", Amount: 3}}, nil
		},
	}

	svc := NewService(tx, users, merch, purchases, transfers)

	got, err := svc.GetInfo(context.Background(), 11)
	if err != nil {
		t.Fatalf("GetInfo() error = %v", err)
	}

	want := domain.WalletInfo{
		Coins:     900,
		Inventory: []domain.InventoryItem{{Type: "pen", Quantity: 2}},
		CoinHistory: domain.CoinHistory{
			Received: []domain.ReceivedTransfer{{FromUser: "bob", Amount: 7}},
			Sent:     []domain.SentTransfer{{ToUser: "kate", Amount: 3}},
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetInfo() mismatch\n got: %+v\nwant: %+v", got, want)
	}
}

func TestService_BuyItem_InsufficientFunds(t *testing.T) {
	tx := &fakeTxManager{}
	users := &fakeUserRepository{
		deductBalanceFn: func(ctx context.Context, userID int64, amount int) (bool, error) {
			return false, nil
		},
		getByIDFn: func(ctx context.Context, userID int64) (domain.User, bool, error) {
			return domain.User{ID: userID}, true, nil
		},
	}
	merch := &fakeMerchRepository{
		getByNameFn: func(ctx context.Context, name string) (domain.MerchItem, bool, error) {
			return domain.MerchItem{ID: 5, Name: name, Price: 100}, true, nil
		},
	}
	purchases := &fakePurchaseRepository{}
	transfers := &fakeTransferRepository{}

	svc := NewService(tx, users, merch, purchases, transfers)

	err := svc.BuyItem(context.Background(), 8, "socks")
	if !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("BuyItem() error = %v, want %v", err, ErrInsufficientFunds)
	}

	if len(purchases.addOrIncrementCalls) != 0 {
		t.Fatalf("AddOrIncrement() should not be called on insufficient funds")
	}
}

func TestService_SendCoin_LocksInAscendingOrder(t *testing.T) {
	tx := &fakeTxManager{}
	users := &fakeUserRepository{
		getByUsernameFn: func(ctx context.Context, username string) (domain.User, bool, error) {
			return domain.User{ID: 10, Username: username, Balance: 100}, true, nil
		},
		getByIDForUpdateFn: func(ctx context.Context, userID int64) (domain.User, bool, error) {
			if userID == 20 {
				return domain.User{ID: 20, Balance: 200}, true, nil
			}
			return domain.User{ID: 10, Balance: 50}, true, nil
		},
	}
	merch := &fakeMerchRepository{}
	purchases := &fakePurchaseRepository{}
	transfers := &fakeTransferRepository{}

	svc := NewService(tx, users, merch, purchases, transfers)

	err := svc.SendCoin(context.Background(), 20, "receiver", 15)
	if err != nil {
		t.Fatalf("SendCoin() error = %v", err)
	}

	wantLockedIDs := []int64{10, 20}
	if !reflect.DeepEqual(users.lockedIDs, wantLockedIDs) {
		t.Fatalf("locked IDs = %v, want %v", users.lockedIDs, wantLockedIDs)
	}
}

func TestService_SendCoin_InsufficientFunds(t *testing.T) {
	tx := &fakeTxManager{}
	users := &fakeUserRepository{
		getByUsernameFn: func(ctx context.Context, username string) (domain.User, bool, error) {
			return domain.User{ID: 4, Username: username}, true, nil
		},
		getByIDForUpdateFn: func(ctx context.Context, userID int64) (domain.User, bool, error) {
			if userID == 3 {
				return domain.User{ID: 3, Balance: 5}, true, nil
			}
			return domain.User{ID: 4, Balance: 1}, true, nil
		},
	}
	merch := &fakeMerchRepository{}
	purchases := &fakePurchaseRepository{}
	transfers := &fakeTransferRepository{}

	svc := NewService(tx, users, merch, purchases, transfers)

	err := svc.SendCoin(context.Background(), 3, "receiver", 10)
	if !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("SendCoin() error = %v, want %v", err, ErrInsufficientFunds)
	}

	if len(users.balanceChanges) != 0 {
		t.Fatalf("ChangeBalance() should not be called when sender has insufficient funds")
	}
	if len(transfers.createCalls) != 0 {
		t.Fatalf("Create() should not be called when sender has insufficient funds")
	}
}

func TestService_SendCoin_Success(t *testing.T) {
	tx := &fakeTxManager{}
	users := &fakeUserRepository{
		getByUsernameFn: func(ctx context.Context, username string) (domain.User, bool, error) {
			return domain.User{ID: 6, Username: username}, true, nil
		},
		getByIDForUpdateFn: func(ctx context.Context, userID int64) (domain.User, bool, error) {
			if userID == 5 {
				return domain.User{ID: 5, Balance: 100}, true, nil
			}
			return domain.User{ID: 6, Balance: 20}, true, nil
		},
	}
	merch := &fakeMerchRepository{}
	purchases := &fakePurchaseRepository{}
	transfers := &fakeTransferRepository{}

	svc := NewService(tx, users, merch, purchases, transfers)

	err := svc.SendCoin(context.Background(), 5, "receiver", 30)
	if err != nil {
		t.Fatalf("SendCoin() error = %v", err)
	}

	wantBalanceChanges := []balanceChange{{userID: 5, amount: -30}, {userID: 6, amount: 30}}
	if !reflect.DeepEqual(users.balanceChanges, wantBalanceChanges) {
		t.Fatalf("ChangeBalance() calls = %+v, want %+v", users.balanceChanges, wantBalanceChanges)
	}

	wantCreateCalls := []transferCreateCall{{senderID: 5, receiverID: 6, amount: 30}}
	if !reflect.DeepEqual(transfers.createCalls, wantCreateCalls) {
		t.Fatalf("Create() calls = %+v, want %+v", transfers.createCalls, wantCreateCalls)
	}
}

func TestService_SendCoin_RejectsSelfTransfer(t *testing.T) {
	tx := &fakeTxManager{}
	users := &fakeUserRepository{
		getByUsernameFn: func(ctx context.Context, username string) (domain.User, bool, error) {
			return domain.User{ID: 77, Username: username}, true, nil
		},
	}
	merch := &fakeMerchRepository{}
	purchases := &fakePurchaseRepository{}
	transfers := &fakeTransferRepository{}

	svc := NewService(tx, users, merch, purchases, transfers)

	err := svc.SendCoin(context.Background(), 77, "self", 1)
	if !errors.Is(err, ErrSelfTransfer) {
		t.Fatalf("SendCoin() error = %v, want %v", err, ErrSelfTransfer)
	}
}
