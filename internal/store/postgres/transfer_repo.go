package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/ra4nd0m/merchshop-go/internal/domain"
)

type TransferRepository struct {
	db *sql.DB
}

func NewTransferRepository(db *sql.DB) *TransferRepository {
	return &TransferRepository{db: db}
}

func (r *TransferRepository) ListReceivedByUserID(ctx context.Context, userID int64) ([]domain.ReceivedTransfer, error) {
	const query = `
		SELECT sender.username, SUM(ct.amount) AS total_amount
		FROM coin_transfers ct
		INNER JOIN users sender ON sender.id = ct.sender_id
		WHERE ct.receiver_id = $1
		GROUP BY sender.username
		ORDER BY sender.username
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("query received transfers: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	transfers := make([]domain.ReceivedTransfer, 0)

	for rows.Next() {
		var item domain.ReceivedTransfer

		if err := rows.Scan(&item.FromUser, &item.Amount); err != nil {
			return nil, fmt.Errorf("scan received transfer row: %w", err)
		}

		transfers = append(transfers, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate received transfer rows: %w", err)
	}

	return transfers, nil
}

func (r *TransferRepository) ListSentByUserID(ctx context.Context, userID int64) ([]domain.SentTransfer, error) {
	const query = `
		SELECT receiver.username, SUM(ct.amount) AS total_amount
		FROM coin_transfers ct
		INNER JOIN users receiver ON receiver.id = ct.receiver_id
		WHERE ct.sender_id = $1
		GROUP BY receiver.username
		ORDER BY receiver.username
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("query sent transfers: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	transfers := make([]domain.SentTransfer, 0)

	for rows.Next() {
		var item domain.SentTransfer

		if err := rows.Scan(&item.ToUser, &item.Amount); err != nil {
			return nil, fmt.Errorf("scan sent transfer row: %w", err)
		}

		transfers = append(transfers, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sent transfer rows: %w", err)
	}

	return transfers, nil
}

func (r *TransferRepository) Create(ctx context.Context, senderID, receiverID int64, amount int) error {
	const query = `
		INSERT INTO coin_transfers (sender_id, receiver_id, amount)
		VALUES ($1, $2, $3)
	`

	exec := executorFromContext(ctx, r.db)

	_, err := exec.ExecContext(ctx, query, senderID, receiverID, amount)
	if err != nil {
		return fmt.Errorf("create transfer: %w", err)
	}

	return nil
}
