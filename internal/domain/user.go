package domain

import "time"

type User struct {
	ID           int64
	Username     string
	PasswordHash string
	Balance      int
	CreatedAt    time.Time
}
