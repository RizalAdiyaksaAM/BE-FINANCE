package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Email        string         `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	PasswordHash string         `gorm:"type:varchar(255);not null" json:"-"`
	FullName     string         `gorm:"type:varchar(255);not null" json:"full_name"`
	Username     string         `gorm:"type:varchar(100);uniqueIndex;not null" json:"username"`
	Phone        string         `gorm:"type:varchar(20)" json:"phone,omitempty"`
	Address      string         `gorm:"type:varchar(255)" json:"address,omitempty"`
	Division     string         `gorm:"type:varchar(100)" json:"division,omitempty"`
	Department   string         `gorm:"type:varchar(100)" json:"department,omitempty"`
	CreatedAt    time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

type UserListItem struct {
	ID         uuid.UUID
	FullName   string
	Username   string
	Email      string
	Phone      string
	Address    string
	Division   string
	Department string
	Role       string
	Status     string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type CreateUserInput struct {
	FullName   string
	Username   string
	Email      string
	Password   string
	Phone      string
	Address    string
	Division   string
	Department string
}

type UpdateUserInput struct {
	FullName   *string
	Username   *string
	Email      *string
	Password   *string
	Phone      *string
	Address    *string
	Division   *string
	Department *string
}

type UserListParams struct {
	CompanyID  uuid.UUID
	Page       int
	Limit      int
	Search     string
	Division   string
	Department string
	SortBy     string
	SortOrder  string
}

type PaginationMeta struct {
	TotalPages  int   `json:"total_pages"`
	TotalRows   int64 `json:"total_rows"`
	CurrentPage int   `json:"current_page"`
	PerPage     int   `json:"per_page"`
}

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	FindByEmail(ctx context.Context, email string) (*User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetListUser(ctx context.Context, params UserListParams) ([]UserListItem, int64, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type UserManagementUsecase interface {
	GetListUser(ctx context.Context, params UserListParams) ([]UserListItem, *PaginationMeta, error)
	GetByID(ctx context.Context, companyID, userID uuid.UUID) (*UserListItem, error)
	CreateUser(ctx context.Context, companyID uuid.UUID, input CreateUserInput) error
	UpdateUser(ctx context.Context, companyID, userID uuid.UUID, input UpdateUserInput) (*User, error)
	DeleteUser(ctx context.Context, companyID, userID uuid.UUID) error
}
