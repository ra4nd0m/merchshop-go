package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ra4nd0m/merchshop-go/internal/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (domain.User, bool, error) {
	const query = `
		SELECT id, username, password_hash, balance, created_at
		FROM users
		WHERE username = $1
	`
	exec := executorFromContext(ctx, r.db)

	var user domain.User

	err := exec.QueryRowContext(ctx, query, username).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.Balance,
		&user.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.User{}, false, nil
		}
		return domain.User{}, false, fmt.Errorf("query user by username: %w", err)
	}

	return user, true, nil
}

func (r *UserRepository) Create(ctx context.Context, username, passwordHash string) (domain.User, error) {
	const query = `
		INSERT INTO users (username, password_hash)
		VALUES ($1, $2)
		RETURNING id, username, password_hash, balance, created_at
	`
	exec := executorFromContext(ctx, r.db)

	var user domain.User

	err := exec.QueryRowContext(ctx, query, username, passwordHash).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.Balance,
		&user.CreatedAt,
	)

	if err != nil {
		return domain.User{}, fmt.Errorf("insert user: %w", err)
	}
	return user, nil
}

func (r *UserRepository) GetByID(ctx context.Context, userID int64) (domain.User, bool, error) {
	const query = `
		SELECT id, username, password_hash, balance, created_at
		FROM users
		WHERE id = $1
	`

	var user domain.User

	exec := executorFromContext(ctx, r.db)
	err := exec.QueryRowContext(ctx, query, userID).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.Balance,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.User{}, false, nil
		}

		return domain.User{}, false, fmt.Errorf("scan user by id: %w", err)
	}

	return user, true, nil
}

func (r *UserRepository) DeductBalance(ctx context.Context, userID int64, amount int) (bool, error) {
	const query = `
		UPDATE users
		SET balance = balance - $2
		WHERE id = $1 AND balance >= $2
		RETURNING balance
	`
	exec := executorFromContext(ctx, r.db)

	var newBalance int
	err := exec.QueryRowContext(ctx, query, userID, amount).Scan(&newBalance)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("deduct balance: %w", err)
	}

	return true, nil
}

func (r *UserRepository) GetByIDForUpdate(ctx context.Context, userID int64) (domain.User, bool, error) {
	const query = `
		SELECT id, username, password_hash, balance, created_at
		FROM users
		WHERE id = $1
		FOR UPDATE
	`

	exec := executorFromContext(ctx, r.db)

	var user domain.User
	err := exec.QueryRowContext(ctx, query, userID).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.Balance,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.User{}, false, nil
		}

		return domain.User{}, false, fmt.Errorf("scan user by id for update: %w", err)
	}

	return user, true, nil
}

func (r *UserRepository) ChangeBalance(ctx context.Context, userID int64, delta int) error {
	const query = `
		UPDATE users
		SET balance = balance + $2
		WHERE id = $1
	`
	exec := executorFromContext(ctx, r.db)

	if _, err := exec.ExecContext(ctx, query, userID, delta); err != nil {
		return fmt.Errorf("change balance: %w", err)
	}

	return nil
}
