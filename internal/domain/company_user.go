package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CompanyUser struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CompanyID uuid.UUID      `gorm:"type:uuid;not null;uniqueIndex:ux_company_user,priority:1;index" json:"company_id"`
	UserID    uuid.UUID      `gorm:"type:uuid;not null;uniqueIndex:ux_company_user,priority:2;index" json:"user_id"`
	Role      string         `gorm:"type:varchar(20);not null" json:"role"`
	Status    string         `gorm:"type:varchar(20);default:'active'" json:"status"`
	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

const (
	StatusActive   = "active"
	StatusInactive = "inactive"
)

type CompanyUserRepository interface {
	Create(ctx context.Context, cu *CompanyUser) error
	GetByUserID(ctx context.Context, userID uuid.UUID) (*CompanyUser, error)
	GetByUserIDAndCompanyID(ctx context.Context, userID, companyID uuid.UUID) (*CompanyUser, error)
	DeleteByUserID(ctx context.Context, userID uuid.UUID) error
}
