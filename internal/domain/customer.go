package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Customer struct {
	ID                 uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CompanyID          uuid.UUID      `gorm:"type:uuid;not null;index" json:"company_id"`
	CodeCustomer       string         `gorm:"type:varchar(10);not null;uniqueIndex:ux_company_customer_code,priority:2" json:"code_customer"`
	Name               string         `gorm:"type:varchar(255);not null" json:"name"`
	Type               string         `gorm:"type:varchar(50)" json:"type,omitempty"`
	Npwp               string         `gorm:"type:varchar(30)" json:"npwp,omitempty"`
	City               string         `gorm:"type:varchar(100)" json:"city,omitempty"`
	Address            string         `gorm:"type:text" json:"address,omitempty"`
	ContactPerson      string         `gorm:"type:varchar(255)" json:"contact_person,omitempty"`
	ContactPersonPhone string         `gorm:"type:varchar(20)" json:"contact_person_phone,omitempty"`
	Status             string         `gorm:"type:varchar(20);default:'active'" json:"status"`
	CreatedBy          uuid.UUID      `gorm:"type:uuid;not null" json:"created_by"`
	UpdatedBy          *uuid.UUID     `gorm:"type:uuid" json:"updated_by,omitempty"`
	CreatedAt          time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt          time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

func (Customer) TableName() string {
	return "customers"
}

type CustomerListItem struct {
	ID                 uuid.UUID  `json:"id"`
	CodeCustomer       string     `json:"code_customer"`
	Name               string     `json:"name"`
	Type               string     `json:"type"`
	Npwp               string     `json:"npwp"`
	City               string     `json:"city"`
	Address            string     `json:"address"`
	ContactPerson      string     `json:"contact_person"`
	ContactPersonPhone string     `json:"contact_person_phone"`
	Status             string     `json:"status"`
	CreatedBy          uuid.UUID  `json:"created_by"`
	CreatorName        string     `json:"creator_name"`
	UpdatedBy          *uuid.UUID `json:"updated_by,omitempty"`
	UpdaterName        string     `json:"updater_name,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type CreateCustomerInput struct {
	Name               string
	Type               string
	Npwp               string
	City               string
	Address            string
	ContactPerson      string
	ContactPersonPhone string
}

type UpdateCustomerInput struct {
	Name               *string
	Type               *string
	Npwp               *string
	City               *string
	Address            *string
	ContactPerson      *string
	ContactPersonPhone *string
	Status             *string
}

type CustomerListParams struct {
	CompanyID uuid.UUID
	Page      int
	Limit     int
	Search    string
	Status    string
	Type      string
	City      string
	SortBy    string
	SortOrder string
}

type CustomerRepository interface {
	Create(ctx context.Context, customer *Customer) error
	GetByID(ctx context.Context, id uuid.UUID) (*Customer, error)
	CountByCompany(ctx context.Context, companyID uuid.UUID) (int64, error)
	GetList(ctx context.Context, params CustomerListParams) ([]CustomerListItem, int64, error)
	Update(ctx context.Context, customer *Customer) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type CustomerUsecase interface {
	Create(ctx context.Context, companyID, userID uuid.UUID, input CreateCustomerInput) error
	GetByID(ctx context.Context, companyID, customerID uuid.UUID) (*Customer, error)
	GetList(ctx context.Context, params CustomerListParams) ([]CustomerListItem, *PaginationMeta, error)
	Update(ctx context.Context, companyID, customerID, userID uuid.UUID, input UpdateCustomerInput) (*Customer, error)
	Delete(ctx context.Context, companyID, customerID uuid.UUID) error
}
