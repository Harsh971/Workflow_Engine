package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/enterprise/workflow-engine/config"
	"github.com/enterprise/workflow-engine/internal/domain"
	pkgerrors "github.com/enterprise/workflow-engine/pkg/errors"
)

type AuthUseCase interface {
	Register(ctx context.Context, email, password, name string) (*domain.User, error)
	Login(ctx context.Context, email, password string) (string, *domain.User, error)
	ValidateToken(ctx context.Context, tokenString string) (*Claims, error)
}

type authUseCase struct {
	userRepo  domain.UserRepository
	jwtConfig config.JWTConfig
}

type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

func NewAuthUseCase(userRepo domain.UserRepository, jwtConfig config.JWTConfig) AuthUseCase {
	return &authUseCase{
		userRepo:  userRepo,
		jwtConfig: jwtConfig,
	}
}

func (u *authUseCase) Register(ctx context.Context, email, password, name string) (*domain.User, error) {
	existingUser, err := u.userRepo.GetByEmail(ctx, email)
	if err == nil && existingUser != nil {
		return nil, pkgerrors.NewConflictError("user with this email already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, pkgerrors.NewInternalError("failed to hash password", false)
	}

	user := &domain.User{
		Email:     email,
		Password:  string(hashedPassword),
		Name:      name,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := u.userRepo.Create(ctx, user); err != nil {
		return nil, pkgerrors.NewInternalError("failed to create user", false)
	}

	user.Password = ""
	return user, nil
}

func (u *authUseCase) Login(ctx context.Context, email, password string) (string, *domain.User, error) {
	user, err := u.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return "", nil, pkgerrors.NewUnauthorizedError("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", nil, pkgerrors.NewUnauthorizedError("invalid credentials")
	}

	token, err := u.generateToken(user)
	if err != nil {
		return "", nil, pkgerrors.NewInternalError("failed to generate token", false)
	}

	user.Password = ""
	return token, user, nil
}

func (u *authUseCase) ValidateToken(ctx context.Context, tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(u.jwtConfig.Secret), nil
	})

	if err != nil {
		return nil, pkgerrors.NewUnauthorizedError("invalid token")
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, pkgerrors.NewUnauthorizedError("invalid token")
}

func (u *authUseCase) generateToken(user *domain.User) (string, error) {
	claims := &Claims{
		UserID: user.ID.String(),
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(u.jwtConfig.Expiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        uuid.New().String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(u.jwtConfig.Secret))
}
