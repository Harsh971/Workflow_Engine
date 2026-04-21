package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/enterprise/workflow-engine/config"
	"github.com/enterprise/workflow-engine/internal/domain"
)

// Mock UserRepository
type mockUserRepository struct {
	users map[string]*domain.User
}

func newMockUserRepository() *mockUserRepository {
	return &mockUserRepository{
		users: make(map[string]*domain.User),
	}
}

func (m *mockUserRepository) Create(ctx context.Context, user *domain.User) error {
	m.users[user.Email] = user
	return nil
}

func (m *mockUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	for _, user := range m.users {
		if user.ID == id {
			return user, nil
		}
	}
	return nil, nil
}

func (m *mockUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	if user, ok := m.users[email]; ok {
		return user, nil
	}
	return nil, nil
}

func (m *mockUserRepository) Update(ctx context.Context, user *domain.User) error {
	m.users[user.Email] = user
	return nil
}

func (m *mockUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	for email, user := range m.users {
		if user.ID == id {
			delete(m.users, email)
			return nil
		}
	}
	return nil
}

func TestAuthUseCase_Register(t *testing.T) {
	userRepo := newMockUserRepository()
	jwtConfig := config.JWTConfig{
		Secret: "test-secret",
		Expiry: 24 * time.Hour,
	}
	authUC := NewAuthUseCase(userRepo, jwtConfig)

	tests := []struct {
		name        string
		email       string
		password    string
		userName    string
		wantErr     bool
		errContains string
	}{
		{
			name:     "successful registration",
			email:    "test@example.com",
			password: "password123",
			userName: "Test User",
			wantErr:  false,
		},
		{
			name:        "duplicate email",
			email:       "test@example.com",
			password:    "password123",
			userName:    "Test User 2",
			wantErr:     true,
			errContains: "already exists",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := authUC.Register(context.Background(), tt.email, tt.password, tt.userName)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Register() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Register() unexpected error: %v", err)
				return
			}

			if user.Email != tt.email {
				t.Errorf("Register() email = %v, want %v", user.Email, tt.email)
			}

			if user.Name != tt.userName {
				t.Errorf("Register() name = %v, want %v", user.Name, tt.userName)
			}

			if user.Password != "" {
				t.Errorf("Register() should not return password")
			}
		})
	}
}

func TestAuthUseCase_Login(t *testing.T) {
	userRepo := newMockUserRepository()
	jwtConfig := config.JWTConfig{
		Secret: "test-secret",
		Expiry: 24 * time.Hour,
	}
	authUC := NewAuthUseCase(userRepo, jwtConfig)

	// First register a user
	email := "test@example.com"
	password := "password123"
	_, err := authUC.Register(context.Background(), email, password, "Test User")
	if err != nil {
		t.Fatalf("Failed to register user: %v", err)
	}

	tests := []struct {
		name        string
		email       string
		password    string
		wantErr     bool
		errContains string
	}{
		{
			name:     "successful login",
			email:    email,
			password: password,
			wantErr:  false,
		},
		{
			name:        "wrong password",
			email:       email,
			password:    "wrongpassword",
			wantErr:     true,
			errContains: "invalid credentials",
		},
		{
			name:        "non-existent user",
			email:       "nonexistent@example.com",
			password:    password,
			wantErr:     true,
			errContains: "invalid credentials",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, user, err := authUC.Login(context.Background(), tt.email, tt.password)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Login() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Login() unexpected error: %v", err)
				return
			}

			if token == "" {
				t.Errorf("Login() expected token but got empty string")
			}

			if user.Email != tt.email {
				t.Errorf("Login() email = %v, want %v", user.Email, tt.email)
			}
		})
	}
}

func TestAuthUseCase_ValidateToken(t *testing.T) {
	userRepo := newMockUserRepository()
	jwtConfig := config.JWTConfig{
		Secret: "test-secret",
		Expiry: 24 * time.Hour,
	}
	authUC := NewAuthUseCase(userRepo, jwtConfig)

	// Register and login to get a valid token
	email := "test@example.com"
	password := "password123"
	_, err := authUC.Register(context.Background(), email, password, "Test User")
	if err != nil {
		t.Fatalf("Failed to register user: %v", err)
	}

	token, _, err := authUC.Login(context.Background(), email, password)
	if err != nil {
		t.Fatalf("Failed to login: %v", err)
	}

	tests := []struct {
		name    string
		token   string
		wantErr bool
	}{
		{
			name:    "valid token",
			token:   token,
			wantErr: false,
		},
		{
			name:    "invalid token",
			token:   "invalid.token.here",
			wantErr: true,
		},
		{
			name:    "empty token",
			token:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, err := authUC.ValidateToken(context.Background(), tt.token)

			if tt.wantErr {
				if err == nil {
					t.Errorf("ValidateToken() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("ValidateToken() unexpected error: %v", err)
				return
			}

			if claims.Email != email {
				t.Errorf("ValidateToken() email = %v, want %v", claims.Email, email)
			}
		})
	}
}
