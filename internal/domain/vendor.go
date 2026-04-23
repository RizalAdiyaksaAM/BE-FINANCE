package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Vendor struct {
	ID                 uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CompanyID          uuid.UUID      `gorm:"type:uuid;not null;index" json:"company_id"`
	CodeVendor         string         `gorm:"type:varchar(10);not null;uniqueIndex:ux_company_vendor_code,priority:2" json:"code_vendor"`
	Name               string         `gorm:"type:varchar(255);not null" json:"name"`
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

func (Vendor) TableName() string {
	return "vendors"
}

type VendorListItem struct {
	ID                 uuid.UUID  `json:"id"`
	CodeVendor         string     `json:"code_vendor"`
	Name               string     `json:"name"`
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

type CreateVendorInput struct {
	Name               string
	Npwp               string
	City               string
	Address            string
	ContactPerson      string
	ContactPersonPhone string
}

type UpdateVendorInput struct {
	Name               *string
	Npwp               *string
	City               *string
	Address            *string
	ContactPerson      *string
	ContactPersonPhone *string
	Status             *string
}

type VendorListParams struct {
	CompanyID uuid.UUID
	Page      int
	Limit     int
	Search    string
	Status    string
	City      string
	SortBy    string
	SortOrder string
}

type VendorRepository interface {
	Create(ctx context.Context, vendor *Vendor) error
	GetByID(ctx context.Context, id uuid.UUID) (*Vendor, error)
	CountByCompany(ctx context.Context, companyID uuid.UUID) (int64, error)
	GetList(ctx context.Context, params VendorListParams) ([]VendorListItem, int64, error)
	Update(ctx context.Context, vendor *Vendor) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type VendorUsecase interface {
	Create(ctx context.Context, companyID, userID uuid.UUID, input CreateVendorInput) error
	GetByID(ctx context.Context, companyID, vendorID uuid.UUID) (*Vendor, error)
	GetList(ctx context.Context, params VendorListParams) ([]VendorListItem, *PaginationMeta, error)
	Update(ctx context.Context, companyID, vendorID, userID uuid.UUID, input UpdateVendorInput) (*Vendor, error)
	Delete(ctx context.Context, companyID, vendorID uuid.UUID) error
}
