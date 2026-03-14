package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ra4nd0m/merchshop-go/internal/domain"
)

type MerchRepository struct {
	db *sql.DB
}

func NewMerchRepository(db *sql.DB) *MerchRepository {
	return &MerchRepository{db: db}
}

func (r *MerchRepository) GetByName(ctx context.Context, name string) (domain.MerchItem, bool, error) {
	const query = `
		SELECT id, name, price, created_at
		FROM merch_items
		WHERE name = $1
	`
	exec := executorFromContext(ctx, r.db)
	var item domain.MerchItem
	err := exec.QueryRowContext(ctx, query, name).Scan(
		&item.ID,
		&item.Name,
		&item.Price,
		&item.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.MerchItem{}, false, nil
		}
		return domain.MerchItem{}, false, fmt.Errorf("query merch item by name: %w", err)
	}

	return item, true, nil
}
