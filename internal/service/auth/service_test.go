package auth_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ra4nd0m/merchshop-go/internal/domain"
	authservice "github.com/ra4nd0m/merchshop-go/internal/service/auth"
)

type fakeUserRepo struct {
	getByUsernameFn func(ctx context.Context, username string) (domain.User, bool, error)
	createFn        func(ctx context.Context, username, passwordHash string) (domain.User, error)

	createdUsername string
	createdHash     string
}

func (f *fakeUserRepo) GetByUsername(ctx context.Context, username string) (domain.User, bool, error) {
	if f.getByUsernameFn != nil {
		return f.getByUsernameFn(ctx, username)
	}
	return domain.User{}, false, nil
}

func (f *fakeUserRepo) Create(ctx context.Context, username, passwordHash string) (domain.User, error) {
	f.createdUsername = username
	f.createdHash = passwordHash
	if f.createFn != nil {
		return f.createFn(ctx, username, passwordHash)
	}
	return domain.User{}, nil
}

type fakePasswordManager struct {
	hashFn    func(password string) (string, error)
	compareFn func(hash, password string) error

	hashInput    string
	compareHash  string
	compareInput string
}

func (f *fakePasswordManager) HashPassword(password string) (string, error) {
	f.hashInput = password
	if f.hashFn != nil {
		return f.hashFn(password)
	}
	return "", nil
}

func (f *fakePasswordManager) ComparePassword(hash, password string) error {
	f.compareHash = hash
	f.compareInput = password
	if f.compareFn != nil {
		return f.compareFn(hash, password)
	}
	return nil
}

type fakeTokenManager struct {
	generateFn func(userID int64, username string) (string, error)

	generatedID       int64
	generatedUsername string
}

func (f *fakeTokenManager) GenerateToken(userID int64, username string) (string, error) {
	f.generatedID = userID
	f.generatedUsername = username
	if f.generateFn != nil {
		return f.generateFn(userID, username)
	}
	return "", nil
}

func TestService_Authenticate_CreatesUserOnFirstLogin(t *testing.T) {
	t.Parallel()

	repo := &fakeUserRepo{
		getByUsernameFn: func(ctx context.Context, username string) (domain.User, bool, error) {
			return domain.User{}, false, nil
		},
		createFn: func(ctx context.Context, username, passwordHash string) (domain.User, error) {
			return domain.User{ID: 42, Username: username, PasswordHash: passwordHash}, nil
		},
	}
	passwords := &fakePasswordManager{
		hashFn: func(password string) (string, error) {
			return "hashed-secret", nil
		},
	}
	tokens := &fakeTokenManager{
		generateFn: func(userID int64, username string) (string, error) {
			return "token-123", nil
		},
	}

	svc := authservice.NewService(repo, passwords, tokens)

	token, err := svc.Authenticate(context.Background(), "  elena  ", "secret123")
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if token != "token-123" {
		t.Fatalf("Authenticate() token = %q, want %q", token, "token-123")
	}

	if repo.createdUsername != "elena" {
		t.Fatalf("Create() username = %q, want %q", repo.createdUsername, "elena")
	}
	if repo.createdHash != "hashed-secret" {
		t.Fatalf("Create() passwordHash = %q, want %q", repo.createdHash, "hashed-secret")
	}
	if passwords.hashInput != "secret123" {
		t.Fatalf("HashPassword() input = %q, want %q", passwords.hashInput, "secret123")
	}
	if tokens.generatedID != 42 || tokens.generatedUsername != "elena" {
		t.Fatalf("GenerateToken() got (%d, %q), want (%d, %q)", tokens.generatedID, tokens.generatedUsername, 42, "elena")
	}
}

func TestService_Authenticate_ExistingUserSuccess(t *testing.T) {
	t.Parallel()

	repo := &fakeUserRepo{
		getByUsernameFn: func(ctx context.Context, username string) (domain.User, bool, error) {
			return domain.User{ID: 9, Username: "kate", PasswordHash: "stored-hash"}, true, nil
		},
	}
	passwords := &fakePasswordManager{}
	tokens := &fakeTokenManager{
		generateFn: func(userID int64, username string) (string, error) {
			return "token-kate", nil
		},
	}

	svc := authservice.NewService(repo, passwords, tokens)

	token, err := svc.Authenticate(context.Background(), "kate", "secret")
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if token != "token-kate" {
		t.Fatalf("Authenticate() token = %q, want %q", token, "token-kate")
	}

	if passwords.compareHash != "stored-hash" || passwords.compareInput != "secret" {
		t.Fatalf("ComparePassword() got (%q, %q), want (%q, %q)", passwords.compareHash, passwords.compareInput, "stored-hash", "secret")
	}
}

func TestService_Authenticate_InvalidCredentials(t *testing.T) {
	t.Parallel()

	repo := &fakeUserRepo{
		getByUsernameFn: func(ctx context.Context, username string) (domain.User, bool, error) {
			return domain.User{ID: 2, Username: "elena", PasswordHash: "hash"}, true, nil
		},
	}
	passwords := &fakePasswordManager{
		compareFn: func(hash, password string) error {
			return errors.New("mismatch")
		},
	}
	tokens := &fakeTokenManager{}

	svc := authservice.NewService(repo, passwords, tokens)

	_, err := svc.Authenticate(context.Background(), "elena", "wrong")
	if !errors.Is(err, authservice.ErrInvalidCredentials) {
		t.Fatalf("Authenticate() error = %v, want %v", err, authservice.ErrInvalidCredentials)
	}
}

func TestService_Authenticate_InvalidInput(t *testing.T) {
	t.Parallel()

	repo := &fakeUserRepo{}
	passwords := &fakePasswordManager{}
	tokens := &fakeTokenManager{}
	svc := authservice.NewService(repo, passwords, tokens)

	tests := []struct {
		name     string
		username string
		password string
	}{
		{name: "empty username", username: "", password: "secret"},
		{name: "empty password", username: "elena", password: ""},
		{name: "username too long", username: strings.Repeat("a", 65), password: "secret"},
		{name: "password too long", username: "elena", password: strings.Repeat("b", 73)},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Authenticate(context.Background(), tc.username, tc.password)
			if !errors.Is(err, authservice.ErrInvalidInput) {
				t.Fatalf("Authenticate() error = %v, want %v", err, authservice.ErrInvalidInput)
			}
		})
	}
}

func TestService_Authenticate_WrapsRepositoryAndTokenErrors(t *testing.T) {
	t.Parallel()

	t.Run("get user by username", func(t *testing.T) {
		repo := &fakeUserRepo{
			getByUsernameFn: func(ctx context.Context, username string) (domain.User, bool, error) {
				return domain.User{}, false, errors.New("db down")
			},
		}
		svc := authservice.NewService(repo, &fakePasswordManager{}, &fakeTokenManager{})

		_, err := svc.Authenticate(context.Background(), "elena", "secret")
		if err == nil || !strings.Contains(err.Error(), "get user by username") {
			t.Fatalf("Authenticate() error = %v, want wrapped get user by username error", err)
		}
	})

	t.Run("hash password", func(t *testing.T) {
		repo := &fakeUserRepo{}
		passwords := &fakePasswordManager{
			hashFn: func(password string) (string, error) {
				return "", errors.New("bcrypt failed")
			},
		}
		svc := authservice.NewService(repo, passwords, &fakeTokenManager{})

		_, err := svc.Authenticate(context.Background(), "elena", "secret")
		if err == nil || !strings.Contains(err.Error(), "hash password") {
			t.Fatalf("Authenticate() error = %v, want wrapped hash password error", err)
		}
	})

	t.Run("create user", func(t *testing.T) {
		repo := &fakeUserRepo{
			createFn: func(ctx context.Context, username, passwordHash string) (domain.User, error) {
				return domain.User{}, errors.New("insert failed")
			},
		}
		passwords := &fakePasswordManager{
			hashFn: func(password string) (string, error) { return "hash", nil },
		}
		svc := authservice.NewService(repo, passwords, &fakeTokenManager{})

		_, err := svc.Authenticate(context.Background(), "elena", "secret")
		if err == nil || !strings.Contains(err.Error(), "create user") {
			t.Fatalf("Authenticate() error = %v, want wrapped create user error", err)
		}
	})

	t.Run("generate token", func(t *testing.T) {
		repo := &fakeUserRepo{
			getByUsernameFn: func(ctx context.Context, username string) (domain.User, bool, error) {
				return domain.User{ID: 3, Username: "elena", PasswordHash: "hash"}, true, nil
			},
		}
		passwords := &fakePasswordManager{}
		tokens := &fakeTokenManager{
			generateFn: func(userID int64, username string) (string, error) {
				return "", errors.New("sign failed")
			},
		}
		svc := authservice.NewService(repo, passwords, tokens)

		_, err := svc.Authenticate(context.Background(), "elena", "secret")
		if err == nil || !strings.Contains(err.Error(), "generate token") {
			t.Fatalf("Authenticate() error = %v, want wrapped generate token error", err)
		}
	})
}
