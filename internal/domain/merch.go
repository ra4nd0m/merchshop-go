package domain

import "time"

type MerchItem struct {
	ID        int64
	Name      string
	Price     int
	CreatedAt time.Time
}
