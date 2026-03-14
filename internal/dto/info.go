package dto

type InventoryItemResponse struct {
	Type     string `json:"type"`
	Quantity int    `json:"quantity"`
}

type ReceivedTransferResponse struct {
	FromUser string `json:"fromUser"`
	Amount   int    `json:"amount"`
}

type SentTransferResponse struct {
	ToUser string `json:"toUser"`
	Amount int    `json:"amount"`
}

type CoinHistoryResponse struct {
	Received []ReceivedTransferResponse `json:"received"`
	Sent     []SentTransferResponse     `json:"sent"`
}

type InfoResponse struct {
	Coins       int                     `json:"coins"`
	Inventory   []InventoryItemResponse `json:"inventory"`
	CoinHistory CoinHistoryResponse     `json:"coinHistory"`
}
