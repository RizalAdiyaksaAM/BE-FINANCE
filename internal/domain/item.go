package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Item struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CompanyID   uuid.UUID      `gorm:"type:uuid;not null;index" json:"company_id"`
	CodeItem    string         `gorm:"type:varchar(10);not null;uniqueIndex:ux_company_item_code,priority:2" json:"code_item"`
	Name        string         `gorm:"type:varchar(255);not null" json:"name"`
	Type        string         `gorm:"type:varchar(50)" json:"type,omitempty"`
	Description string         `gorm:"type:text" json:"description,omitempty"`
	Status      string         `gorm:"type:varchar(20);default:'active'" json:"status"`
	CreatedBy   uuid.UUID      `gorm:"type:uuid;not null" json:"created_by"`
	UpdatedBy   *uuid.UUID     `gorm:"type:uuid" json:"updated_by,omitempty"`
	CreatedAt   time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

func (Item) TableName() string {
	return "items"
}

type ItemListItem struct {
	ID          uuid.UUID  `json:"id"`
	CodeItem    string     `json:"code_item"`
	Name        string     `json:"name"`
	Type        string     `json:"type"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	CreatedBy   uuid.UUID  `json:"created_by"`
	CreatorName string     `json:"creator_name"`
	UpdatedBy   *uuid.UUID `json:"updated_by,omitempty"`
	UpdaterName string     `json:"updater_name,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type CreateItemInput struct {
	Name        string
	Type        string
	Description string
}

type UpdateItemInput struct {
	Name        *string
	Type        *string
	Description *string
	Status      *string
}

type ItemListParams struct {
	CompanyID uuid.UUID
	Page      int
	Limit     int
	Search    string
	Status    string
	Type      string
	SortBy    string
	SortOrder string
}

type ItemRepository interface {
	Create(ctx context.Context, item *Item) error
	GetByID(ctx context.Context, id uuid.UUID) (*Item, error)
	CountByCompany(ctx context.Context, companyID uuid.UUID) (int64, error)
	GetList(ctx context.Context, params ItemListParams) ([]ItemListItem, int64, error)
	Update(ctx context.Context, item *Item) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type ItemUsecase interface {
	Create(ctx context.Context, companyID, userID uuid.UUID, input CreateItemInput) error
	GetByID(ctx context.Context, companyID, itemID uuid.UUID) (*Item, error)
	GetList(ctx context.Context, params ItemListParams) ([]ItemListItem, *PaginationMeta, error)
	Update(ctx context.Context, companyID, itemID, userID uuid.UUID, input UpdateItemInput) (*Item, error)
	Delete(ctx context.Context, companyID, itemID uuid.UUID) error
}
