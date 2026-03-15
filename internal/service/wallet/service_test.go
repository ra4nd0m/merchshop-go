package wallet

import (
	"context"
	"errors"
	"testing"

	"github.com/ra4nd0m/merchshop-go/internal/domain"
	walletmocks "github.com/ra4nd0m/merchshop-go/test/mocks/wallet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type serviceFixture struct {
	txManager *walletmocks.MockTxManager
	users     *walletmocks.MockUserRepository
	merch     *walletmocks.MockMerchRepository
	purchases *walletmocks.MockPurchaseRepository
	transfers *walletmocks.MockTransferRepository
	service   *Service
}

func newServiceFixture(t *testing.T) *serviceFixture {
	t.Helper()

	txManager := walletmocks.NewMockTxManager(t)
	users := walletmocks.NewMockUserRepository(t)
	merch := walletmocks.NewMockMerchRepository(t)
	purchases := walletmocks.NewMockPurchaseRepository(t)
	transfers := walletmocks.NewMockTransferRepository(t)

	return &serviceFixture{
		txManager: txManager,
		users:     users,
		merch:     merch,
		purchases: purchases,
		transfers: transfers,
		service:   NewService(txManager, users, merch, purchases, transfers),
	}
}

func expectTransaction(t *testing.T, txManager *walletmocks.MockTxManager, ctx context.Context) {
	t.Helper()

	txManager.EXPECT().
		WithinTransaction(ctx, mock.Anything).
		RunAndReturn(func(txCtx context.Context, fn func(context.Context) error) error {
			return fn(txCtx)
		})
}

func TestNewService(t *testing.T) {
	t.Parallel()

	// Arrange
	fixture := newServiceFixture(t)

	// Act
	service := fixture.service

	// Assert
	require.NotNil(t, service)
	assert.Same(t, fixture.txManager, service.txManager)
	assert.Same(t, fixture.users, service.users)
	assert.Same(t, fixture.merch, service.merch)
	assert.Same(t, fixture.purchases, service.purchases)
	assert.Same(t, fixture.transfers, service.transfers)
}

func TestGetInfo_ReturnsWalletInfo(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)
	user := domain.User{ID: 1, Balance: 150}
	inventory := []domain.InventoryItem{{Type: "cup", Quantity: 2}}
	received := []domain.ReceivedTransfer{{FromUser: "alice", Amount: 30}}
	sent := []domain.SentTransfer{{ToUser: "bob", Amount: 10}}

	fixture.users.EXPECT().GetByID(ctx, int64(1)).Return(user, true, nil)
	fixture.purchases.EXPECT().ListByUserID(ctx, int64(1)).Return(inventory, nil)
	fixture.transfers.EXPECT().ListReceivedByUserID(ctx, int64(1)).Return(received, nil)
	fixture.transfers.EXPECT().ListSentByUserID(ctx, int64(1)).Return(sent, nil)

	// Act
	info, err := fixture.service.GetInfo(ctx, 1)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, domain.WalletInfo{
		Coins:     150,
		Inventory: inventory,
		CoinHistory: domain.CoinHistory{
			Received: received,
			Sent:     sent,
		},
	}, info)
}

func TestGetInfo_ReturnsWrappedErrorWhenGetByIDFails(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)
	getErr := errors.New("db error")

	fixture.users.EXPECT().GetByID(ctx, int64(1)).Return(domain.User{}, false, getErr)

	// Act
	info, err := fixture.service.GetInfo(ctx, 1)

	// Assert
	require.ErrorIs(t, err, getErr)
	assert.ErrorContains(t, err, "get user by id")
	assert.Equal(t, domain.WalletInfo{}, info)
}

func TestGetInfo_ReturnsUserNotFoundWhenUserMissing(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)

	fixture.users.EXPECT().GetByID(ctx, int64(1)).Return(domain.User{}, false, nil)

	// Act
	info, err := fixture.service.GetInfo(ctx, 1)

	// Assert
	require.ErrorIs(t, err, ErrUserNotFound)
	assert.Equal(t, domain.WalletInfo{}, info)
}

func TestGetInfo_ReturnsWrappedErrorWhenListInventoryFails(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)
	listErr := errors.New("list inventory failed")

	fixture.users.EXPECT().GetByID(ctx, int64(1)).Return(domain.User{ID: 1}, true, nil)
	fixture.purchases.EXPECT().ListByUserID(ctx, int64(1)).Return(nil, listErr)

	// Act
	info, err := fixture.service.GetInfo(ctx, 1)

	// Assert
	require.ErrorIs(t, err, listErr)
	assert.ErrorContains(t, err, "list inventory")
	assert.Equal(t, domain.WalletInfo{}, info)
}

func TestGetInfo_ReturnsWrappedErrorWhenListReceivedTransfersFails(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)
	listErr := errors.New("list received failed")

	fixture.users.EXPECT().GetByID(ctx, int64(1)).Return(domain.User{ID: 1}, true, nil)
	fixture.purchases.EXPECT().ListByUserID(ctx, int64(1)).Return(nil, nil)
	fixture.transfers.EXPECT().ListReceivedByUserID(ctx, int64(1)).Return(nil, listErr)

	// Act
	info, err := fixture.service.GetInfo(ctx, 1)

	// Assert
	require.ErrorIs(t, err, listErr)
	assert.ErrorContains(t, err, "list received transfers")
	assert.Equal(t, domain.WalletInfo{}, info)
}

func TestGetInfo_ReturnsWrappedErrorWhenListSentTransfersFails(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)
	listErr := errors.New("list sent failed")

	fixture.users.EXPECT().GetByID(ctx, int64(1)).Return(domain.User{ID: 1}, true, nil)
	fixture.purchases.EXPECT().ListByUserID(ctx, int64(1)).Return(nil, nil)
	fixture.transfers.EXPECT().ListReceivedByUserID(ctx, int64(1)).Return(nil, nil)
	fixture.transfers.EXPECT().ListSentByUserID(ctx, int64(1)).Return(nil, listErr)

	// Act
	info, err := fixture.service.GetInfo(ctx, 1)

	// Assert
	require.ErrorIs(t, err, listErr)
	assert.ErrorContains(t, err, "list sent transfers")
	assert.Equal(t, domain.WalletInfo{}, info)
}

func TestBuyItem_ReturnsInvalidInputWhenItemNameEmpty(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)

	// Act
	err := fixture.service.BuyItem(ctx, 1, "   ")

	// Assert
	require.ErrorIs(t, err, ErrInvalidInput)
	assert.ErrorContains(t, err, "item is required")
}

func TestBuyItem_ReturnsWrappedErrorWhenGetMerchFails(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)
	merchErr := errors.New("merch lookup failed")

	expectTransaction(t, fixture.txManager, ctx)
	fixture.merch.EXPECT().GetByName(ctx, "cap").Return(domain.MerchItem{}, false, merchErr)

	// Act
	err := fixture.service.BuyItem(ctx, 1, "cap")

	// Assert
	require.ErrorIs(t, err, merchErr)
	assert.ErrorContains(t, err, "get merch by name")
}

func TestBuyItem_ReturnsItemNotFoundWhenMerchMissing(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)

	expectTransaction(t, fixture.txManager, ctx)
	fixture.merch.EXPECT().GetByName(ctx, "cap").Return(domain.MerchItem{}, false, nil)

	// Act
	err := fixture.service.BuyItem(ctx, 1, "cap")

	// Assert
	require.ErrorIs(t, err, ErrItemNotFound)
}

func TestBuyItem_ReturnsWrappedErrorWhenDeductBalanceFails(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)
	deductErr := errors.New("deduct failed")

	expectTransaction(t, fixture.txManager, ctx)
	fixture.merch.EXPECT().GetByName(ctx, "cap").Return(domain.MerchItem{ID: 2, Price: 50}, true, nil)
	fixture.users.EXPECT().DeductBalance(ctx, int64(1), 50).Return(false, deductErr)

	// Act
	err := fixture.service.BuyItem(ctx, 1, "cap")

	// Assert
	require.ErrorIs(t, err, deductErr)
	assert.ErrorContains(t, err, "deduct balance")
}

func TestBuyItem_ReturnsWrappedErrorWhenRecheckUserFails(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)
	recheckErr := errors.New("recheck failed")

	expectTransaction(t, fixture.txManager, ctx)
	fixture.merch.EXPECT().GetByName(ctx, "cap").Return(domain.MerchItem{ID: 2, Price: 50}, true, nil)
	fixture.users.EXPECT().DeductBalance(ctx, int64(1), 50).Return(false, nil)
	fixture.users.EXPECT().GetByID(ctx, int64(1)).Return(domain.User{}, false, recheckErr)

	// Act
	err := fixture.service.BuyItem(ctx, 1, "cap")

	// Assert
	require.ErrorIs(t, err, recheckErr)
	assert.ErrorContains(t, err, "recheck user existence")
}

func TestBuyItem_ReturnsUserNotFoundWhenBalanceDeductionFailsAndUserMissing(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)

	expectTransaction(t, fixture.txManager, ctx)
	fixture.merch.EXPECT().GetByName(ctx, "cap").Return(domain.MerchItem{ID: 2, Price: 50}, true, nil)
	fixture.users.EXPECT().DeductBalance(ctx, int64(1), 50).Return(false, nil)
	fixture.users.EXPECT().GetByID(ctx, int64(1)).Return(domain.User{}, false, nil)

	// Act
	err := fixture.service.BuyItem(ctx, 1, "cap")

	// Assert
	require.ErrorIs(t, err, ErrUserNotFound)
}

func TestBuyItem_ReturnsInsufficientFundsWhenBalanceDeductionFailsAndUserExists(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)

	expectTransaction(t, fixture.txManager, ctx)
	fixture.merch.EXPECT().GetByName(ctx, "cap").Return(domain.MerchItem{ID: 2, Price: 50}, true, nil)
	fixture.users.EXPECT().DeductBalance(ctx, int64(1), 50).Return(false, nil)
	fixture.users.EXPECT().GetByID(ctx, int64(1)).Return(domain.User{ID: 1}, true, nil)

	// Act
	err := fixture.service.BuyItem(ctx, 1, "cap")

	// Assert
	require.ErrorIs(t, err, ErrInsufficientFunds)
}

func TestBuyItem_ReturnsWrappedErrorWhenAddPurchaseFails(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)
	addErr := errors.New("add purchase failed")

	expectTransaction(t, fixture.txManager, ctx)
	fixture.merch.EXPECT().GetByName(ctx, "cap").Return(domain.MerchItem{ID: 2, Price: 50}, true, nil)
	fixture.users.EXPECT().DeductBalance(ctx, int64(1), 50).Return(true, nil)
	fixture.purchases.EXPECT().AddOrIncrement(ctx, int64(1), int64(2)).Return(addErr)

	// Act
	err := fixture.service.BuyItem(ctx, 1, "cap")

	// Assert
	require.ErrorIs(t, err, addErr)
	assert.ErrorContains(t, err, "add purchase")
}

func TestBuyItem_BuysItemSuccessfully(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)

	expectTransaction(t, fixture.txManager, ctx)
	fixture.merch.EXPECT().GetByName(ctx, "cap").Return(domain.MerchItem{ID: 2, Price: 50}, true, nil)
	fixture.users.EXPECT().DeductBalance(ctx, int64(1), 50).Return(true, nil)
	fixture.purchases.EXPECT().AddOrIncrement(ctx, int64(1), int64(2)).Return(nil)

	// Act
	err := fixture.service.BuyItem(ctx, 1, "cap")

	// Assert
	require.NoError(t, err)
}

func TestSendCoin_ReturnsInvalidInputWhenRecipientEmpty(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)

	// Act
	err := fixture.service.SendCoin(ctx, 1, "   ", 10)

	// Assert
	require.ErrorIs(t, err, ErrInvalidInput)
	assert.ErrorContains(t, err, "recipient username is required")
}

func TestSendCoin_ReturnsInvalidInputWhenAmountIsNotPositive(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)

	// Act
	err := fixture.service.SendCoin(ctx, 1, "alice", 0)

	// Assert
	require.ErrorIs(t, err, ErrInvalidInput)
	assert.ErrorContains(t, err, "amount must be positive")
}

func TestSendCoin_ReturnsWrappedErrorWhenGetReceiverFails(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)
	receiverErr := errors.New("receiver lookup failed")

	expectTransaction(t, fixture.txManager, ctx)
	fixture.users.EXPECT().GetByUsername(ctx, "alice").Return(domain.User{}, false, receiverErr)

	// Act
	err := fixture.service.SendCoin(ctx, 1, "alice", 10)

	// Assert
	require.ErrorIs(t, err, receiverErr)
	assert.ErrorContains(t, err, "get receiver by username")
}

func TestSendCoin_ReturnsReceiverNotFoundWhenReceiverMissing(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)

	expectTransaction(t, fixture.txManager, ctx)
	fixture.users.EXPECT().GetByUsername(ctx, "alice").Return(domain.User{}, false, nil)

	// Act
	err := fixture.service.SendCoin(ctx, 1, "alice", 10)

	// Assert
	require.ErrorIs(t, err, ErrReceiverNotFound)
}

func TestSendCoin_ReturnsSelfTransferWhenReceiverMatchesSender(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)

	expectTransaction(t, fixture.txManager, ctx)
	fixture.users.EXPECT().GetByUsername(ctx, "alice").Return(domain.User{ID: 1, Username: "alice"}, true, nil)

	// Act
	err := fixture.service.SendCoin(ctx, 1, "alice", 10)

	// Assert
	require.ErrorIs(t, err, ErrSelfTransfer)
}

func TestSendCoin_ReturnsWrappedErrorWhenLockSenderFailsOnSenderFirstPath(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)
	lockErr := errors.New("lock sender failed")

	expectTransaction(t, fixture.txManager, ctx)
	fixture.users.EXPECT().GetByUsername(ctx, "alice").Return(domain.User{ID: 2, Username: "alice"}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(1)).Return(domain.User{}, false, lockErr)

	// Act
	err := fixture.service.SendCoin(ctx, 1, "alice", 10)

	// Assert
	require.ErrorIs(t, err, lockErr)
	assert.ErrorContains(t, err, "lock sender")
}

func TestSendCoin_ReturnsUserNotFoundWhenSenderMissingOnSenderFirstPath(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)

	expectTransaction(t, fixture.txManager, ctx)
	fixture.users.EXPECT().GetByUsername(ctx, "alice").Return(domain.User{ID: 2, Username: "alice"}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(1)).Return(domain.User{}, false, nil)

	// Act
	err := fixture.service.SendCoin(ctx, 1, "alice", 10)

	// Assert
	require.ErrorIs(t, err, ErrUserNotFound)
}

func TestSendCoin_ReturnsWrappedErrorWhenLockReceiverFailsOnSenderFirstPath(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)
	lockErr := errors.New("lock receiver failed")

	expectTransaction(t, fixture.txManager, ctx)
	fixture.users.EXPECT().GetByUsername(ctx, "alice").Return(domain.User{ID: 2, Username: "alice"}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(1)).Return(domain.User{ID: 1, Balance: 100}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(2)).Return(domain.User{}, false, lockErr)

	// Act
	err := fixture.service.SendCoin(ctx, 1, "alice", 10)

	// Assert
	require.ErrorIs(t, err, lockErr)
	assert.ErrorContains(t, err, "lock receiver")
}

func TestSendCoin_ReturnsReceiverNotFoundWhenReceiverMissingOnSenderFirstPath(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)

	expectTransaction(t, fixture.txManager, ctx)
	fixture.users.EXPECT().GetByUsername(ctx, "alice").Return(domain.User{ID: 2, Username: "alice"}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(1)).Return(domain.User{ID: 1, Balance: 100}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(2)).Return(domain.User{}, false, nil)

	// Act
	err := fixture.service.SendCoin(ctx, 1, "alice", 10)

	// Assert
	require.ErrorIs(t, err, ErrReceiverNotFound)
}

func TestSendCoin_ReturnsWrappedErrorWhenLockReceiverFailsOnReceiverFirstPath(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)
	lockErr := errors.New("lock receiver failed")

	expectTransaction(t, fixture.txManager, ctx)
	fixture.users.EXPECT().GetByUsername(ctx, "alice").Return(domain.User{ID: 2, Username: "alice"}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(2)).Return(domain.User{}, false, lockErr)

	// Act
	err := fixture.service.SendCoin(ctx, 3, "alice", 10)

	// Assert
	require.ErrorIs(t, err, lockErr)
	assert.ErrorContains(t, err, "lock receiver")
}

func TestSendCoin_ReturnsReceiverNotFoundWhenReceiverMissingOnReceiverFirstPath(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)

	expectTransaction(t, fixture.txManager, ctx)
	fixture.users.EXPECT().GetByUsername(ctx, "alice").Return(domain.User{ID: 2, Username: "alice"}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(2)).Return(domain.User{}, false, nil)

	// Act
	err := fixture.service.SendCoin(ctx, 3, "alice", 10)

	// Assert
	require.ErrorIs(t, err, ErrReceiverNotFound)
}

func TestSendCoin_ReturnsWrappedErrorWhenLockSenderFailsOnReceiverFirstPath(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)
	lockErr := errors.New("lock sender failed")

	expectTransaction(t, fixture.txManager, ctx)
	fixture.users.EXPECT().GetByUsername(ctx, "alice").Return(domain.User{ID: 2, Username: "alice"}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(2)).Return(domain.User{ID: 2}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(3)).Return(domain.User{}, false, lockErr)

	// Act
	err := fixture.service.SendCoin(ctx, 3, "alice", 10)

	// Assert
	require.ErrorIs(t, err, lockErr)
	assert.ErrorContains(t, err, "lock sender")
}

func TestSendCoin_ReturnsUserNotFoundWhenSenderMissingOnReceiverFirstPath(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)

	expectTransaction(t, fixture.txManager, ctx)
	fixture.users.EXPECT().GetByUsername(ctx, "alice").Return(domain.User{ID: 2, Username: "alice"}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(2)).Return(domain.User{ID: 2}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(3)).Return(domain.User{}, false, nil)

	// Act
	err := fixture.service.SendCoin(ctx, 3, "alice", 10)

	// Assert
	require.ErrorIs(t, err, ErrUserNotFound)
}

func TestSendCoin_ReturnsInsufficientFundsWhenSenderBalanceTooLow(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)

	expectTransaction(t, fixture.txManager, ctx)
	fixture.users.EXPECT().GetByUsername(ctx, "alice").Return(domain.User{ID: 2, Username: "alice"}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(1)).Return(domain.User{ID: 1, Balance: 5}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(2)).Return(domain.User{ID: 2}, true, nil)

	// Act
	err := fixture.service.SendCoin(ctx, 1, "alice", 10)

	// Assert
	require.ErrorIs(t, err, ErrInsufficientFunds)
}

func TestSendCoin_ReturnsWrappedErrorWhenDeductSenderBalanceFails(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)
	changeErr := errors.New("deduct sender failed")

	expectTransaction(t, fixture.txManager, ctx)
	fixture.users.EXPECT().GetByUsername(ctx, "alice").Return(domain.User{ID: 2, Username: "alice"}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(1)).Return(domain.User{ID: 1, Balance: 20}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(2)).Return(domain.User{ID: 2}, true, nil)
	fixture.users.EXPECT().ChangeBalance(ctx, int64(1), -10).Return(changeErr)

	// Act
	err := fixture.service.SendCoin(ctx, 1, "alice", 10)

	// Assert
	require.ErrorIs(t, err, changeErr)
	assert.ErrorContains(t, err, "deduct sender balance")
}

func TestSendCoin_ReturnsWrappedErrorWhenAddReceiverBalanceFails(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)
	changeErr := errors.New("add receiver failed")

	expectTransaction(t, fixture.txManager, ctx)
	fixture.users.EXPECT().GetByUsername(ctx, "alice").Return(domain.User{ID: 2, Username: "alice"}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(1)).Return(domain.User{ID: 1, Balance: 20}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(2)).Return(domain.User{ID: 2}, true, nil)
	fixture.users.EXPECT().ChangeBalance(ctx, int64(1), -10).Return(nil)
	fixture.users.EXPECT().ChangeBalance(ctx, int64(2), 10).Return(changeErr)

	// Act
	err := fixture.service.SendCoin(ctx, 1, "alice", 10)

	// Assert
	require.ErrorIs(t, err, changeErr)
	assert.ErrorContains(t, err, "add receiver balance")
}

func TestSendCoin_ReturnsWrappedErrorWhenCreateTransferFails(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)
	createErr := errors.New("create transfer failed")

	expectTransaction(t, fixture.txManager, ctx)
	fixture.users.EXPECT().GetByUsername(ctx, "alice").Return(domain.User{ID: 2, Username: "alice"}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(1)).Return(domain.User{ID: 1, Balance: 20}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(2)).Return(domain.User{ID: 2}, true, nil)
	fixture.users.EXPECT().ChangeBalance(ctx, int64(1), -10).Return(nil)
	fixture.users.EXPECT().ChangeBalance(ctx, int64(2), 10).Return(nil)
	fixture.transfers.EXPECT().Create(ctx, int64(1), int64(2), 10).Return(createErr)

	// Act
	err := fixture.service.SendCoin(ctx, 1, "alice", 10)

	// Assert
	require.ErrorIs(t, err, createErr)
	assert.ErrorContains(t, err, "create transfer record")
}

func TestSendCoin_SendsCoinsSuccessfullyWhenSenderLocksFirst(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)

	expectTransaction(t, fixture.txManager, ctx)
	fixture.users.EXPECT().GetByUsername(ctx, "alice").Return(domain.User{ID: 2, Username: "alice"}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(1)).Return(domain.User{ID: 1, Balance: 20}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(2)).Return(domain.User{ID: 2}, true, nil)
	fixture.users.EXPECT().ChangeBalance(ctx, int64(1), -10).Return(nil)
	fixture.users.EXPECT().ChangeBalance(ctx, int64(2), 10).Return(nil)
	fixture.transfers.EXPECT().Create(ctx, int64(1), int64(2), 10).Return(nil)

	// Act
	err := fixture.service.SendCoin(ctx, 1, "alice", 10)

	// Assert
	require.NoError(t, err)
}

func TestSendCoin_SendsCoinsSuccessfullyWhenReceiverLocksFirst(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx := context.Background()
	fixture := newServiceFixture(t)

	expectTransaction(t, fixture.txManager, ctx)
	fixture.users.EXPECT().GetByUsername(ctx, "alice").Return(domain.User{ID: 2, Username: "alice"}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(2)).Return(domain.User{ID: 2}, true, nil)
	fixture.users.EXPECT().GetByIDForUpdate(ctx, int64(3)).Return(domain.User{ID: 3, Balance: 20}, true, nil)
	fixture.users.EXPECT().ChangeBalance(ctx, int64(3), -10).Return(nil)
	fixture.users.EXPECT().ChangeBalance(ctx, int64(2), 10).Return(nil)
	fixture.transfers.EXPECT().Create(ctx, int64(3), int64(2), 10).Return(nil)

	// Act
	err := fixture.service.SendCoin(ctx, 3, "alice", 10)

	// Assert
	require.NoError(t, err)
}
