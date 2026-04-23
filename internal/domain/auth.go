package domain

import (
	"context"

	"github.com/google/uuid"
)

type RegisterInput struct {
	FullName    string
	Username    string
	Email       string
	Password    string
	CompanyName string
	Phone       string
	Address     string
	Division    string
	Department  string
}

type AuthUsecase interface {
	Register(ctx context.Context, req RegisterInput) error
	Login(ctx context.Context, email, password string) (string, error)
	Logout(ctx context.Context, authUUID string) error
	ValidateSession(ctx context.Context, authUUID string, userID uuid.UUID) error
	GetProfile(ctx context.Context, userID uuid.UUID) (*User, *Company, *CompanyUser, error)
	RefreshToken(ctx context.Context, oldToken string) (string, error)
}

type TokenService interface {
	GenerateToken(user *User, role string, companyID uuid.UUID, authUUID string) (string, int64, error)
	ParseTokenClaims(tokenString string) (userID uuid.UUID, authUUID string, role string, companyID uuid.UUID, err error)
}

type CryptoService interface {
	HashPasswordFromFE(enc string) (string, error)
	ComparePassword(hashedPassword string, encryptedPasswordFromFE string) error
}
