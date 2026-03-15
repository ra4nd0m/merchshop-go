package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/ra4nd0m/merchshop-go/internal/domain"
)

type PurchaseRepository struct {
	db *sql.DB
}

func NewPurchaseRepository(db *sql.DB) *PurchaseRepository {
	return &PurchaseRepository{db: db}
}

func (r *PurchaseRepository) ListByUserID(ctx context.Context, userID int64) ([]domain.InventoryItem, error) {
	const query = `
		SELECT m.name, p.quantity
		FROM purchases p
		INNER JOIN merch_items m ON m.id = p.merch_item_id
		WHERE p.user_id = $1
		ORDER BY m.name
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("query purchases by user id: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	items := make([]domain.InventoryItem, 0)

	for rows.Next() {
		var item domain.InventoryItem

		if err := rows.Scan(&item.Type, &item.Quantity); err != nil {
			return nil, fmt.Errorf("scan purchase row: %w", err)
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate purchase rows: %w", err)
	}

	return items, nil
}

func (r *PurchaseRepository) AddOrIncrement(ctx context.Context, userID, merchItemID int64) error {
	const query = `
		INSERT INTO purchases (user_id, merch_item_id, quantity)
		VALUES ($1, $2, 1)
		ON CONFLICT (user_id, merch_item_id) 
		DO UPDATE SET quantity = purchases.quantity + 1
	`

	exec := executorFromContext(ctx, r.db)

	if _, err := exec.ExecContext(ctx, query, userID, merchItemID); err != nil {
		return fmt.Errorf("add or increment purchase: %w", err)
	}
	return nil
}
