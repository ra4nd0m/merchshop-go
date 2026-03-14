package auth

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/ra4nd0m/merchshop-go/internal/domain"
)

type UserRepository interface {
	GetByUsername(ctx context.Context, username string) (domain.User, bool, error)
	Create(ctx context.Context, username, passwordHash string) (domain.User, error)
}

type PasswordManager interface {
	HashPassword(password string) (string, error)
	ComparePassword(hash, password string) error
}

type TokenManager interface {
	GenerateToken(userID int64, username string) (string, error)
}

type Service struct {
	users     UserRepository
	passwords PasswordManager
	tokens    TokenManager
}

func NewService(users UserRepository, passwords PasswordManager, tokens TokenManager) *Service {
	return &Service{
		users:     users,
		passwords: passwords,
		tokens:    tokens,
	}
}

func (s *Service) Authenticate(ctx context.Context, username, password string) (string, error) {
	username = strings.TrimSpace(username)
	if err := validateCredentials(username, password); err != nil {
		return "", err
	}

	user, found, err := s.users.GetByUsername(ctx, username)
	if err != nil {
		return "", fmt.Errorf("get user by username: %w", err)
	}

	if !found {
		passwordHash, err := s.passwords.HashPassword(password)
		if err != nil {
			return "", fmt.Errorf("hash password: %w", err)
		}

		user, err = s.users.Create(ctx, username, passwordHash)
		if err != nil {
			return "", fmt.Errorf("create user: %w", err)
		}
	} else {
		if err := s.passwords.ComparePassword(user.PasswordHash, password); err != nil {
			return "", ErrInvalidCredentials
		}
	}
	token, err := s.tokens.GenerateToken(user.ID, user.Username)
	if err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}

	return token, nil
}

func validateCredentials(username, password string) error {
	switch {
	case username == "":
		return fmt.Errorf("%w: username is required", ErrInvalidInput)
	case password == "":
		return fmt.Errorf("%w: password is required", ErrInvalidInput)
	case utf8.RuneCountInString(username) > 64:
		return fmt.Errorf("%w: username is too long", ErrInvalidInput)
	case len(password) > 72:
		return fmt.Errorf("%w: password is too long", ErrInvalidInput)
	default:
		return nil
	}
}
