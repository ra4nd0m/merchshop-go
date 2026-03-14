package domain

type InventoryItem struct {
	Type     string
	Quantity int
}

type ReceivedTransfer struct {
	FromUser string
	Amount   int
}

type SentTransfer struct {
	ToUser string
	Amount int
}

type CoinHistory struct {
	Received []ReceivedTransfer
	Sent     []SentTransfer
}

type WalletInfo struct {
	Coins       int
	Inventory   []InventoryItem
	CoinHistory CoinHistory
}
