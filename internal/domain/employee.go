package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Employee struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CompanyID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"company_id"`
	NoEmployee   string         `gorm:"type:varchar(50);not null;uniqueIndex:ux_company_no_employee,priority:2" json:"no_employee"`
	FullName     string         `gorm:"type:varchar(255);not null" json:"full_name"`
	Phone        string         `gorm:"type:varchar(20)" json:"phone,omitempty"`
	FamilyCardNo string         `gorm:"type:varchar(30)" json:"family_card_no,omitempty"`
	NationalIDNo string         `gorm:"type:varchar(30)" json:"national_id_no,omitempty"`
	NpwpNo       string         `gorm:"type:varchar(30)" json:"npwp_no,omitempty"`
	SpouseName   string         `gorm:"type:varchar(255)" json:"spouse_name,omitempty"`
	SpousePhone  string         `gorm:"type:varchar(20)" json:"spouse_phone,omitempty"`
	TaxStatus    string         `gorm:"type:varchar(10)" json:"tax_status,omitempty"`
	Address      string         `gorm:"type:text" json:"address,omitempty"`
	Status       string         `gorm:"type:varchar(20);default:'active'" json:"status"`
	Description  string         `gorm:"type:text" json:"description,omitempty"`
	CreatedBy    uuid.UUID      `gorm:"type:uuid;not null" json:"created_by"`
	CreatedAt    time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

func (Employee) TableName() string {
	return "employees"
}

// Composite unique: no_employee per company
func (e Employee) UniqueIndex() string {
	return "ux_company_no_employee"
}

type EmployeeListItem struct {
	ID           uuid.UUID `json:"id"`
	NoEmployee   string    `json:"no_employee"`
	FullName     string    `json:"full_name"`
	Phone        string    `json:"phone"`
	FamilyCardNo string    `json:"family_card_no"`
	NationalIDNo string    `json:"national_id_no"`
	NpwpNo       string    `json:"npwp_no"`
	SpouseName   string    `json:"spouse_name"`
	SpousePhone  string    `json:"spouse_phone"`
	TaxStatus    string    `json:"tax_status"`
	Address      string    `json:"address"`
	Status       string    `json:"status"`
	Description  string    `json:"description"`
	CreatedBy    uuid.UUID `json:"created_by"`
	CreatorName  string    `json:"creator_name"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateEmployeeInput struct {
	FullName     string
	Phone        string
	FamilyCardNo string
	NationalIDNo string
	NpwpNo       string
	SpouseName   string
	SpousePhone  string
	TaxStatus    string
	Address      string
	Description  string
}

type UpdateEmployeeInput struct {
	FullName     *string
	Phone        *string
	FamilyCardNo *string
	NationalIDNo *string
	NpwpNo       *string
	SpouseName   *string
	SpousePhone  *string
	TaxStatus    *string
	Address      *string
	Description  *string
}

type EmployeeListParams struct {
	CompanyID uuid.UUID
	Page      int
	Limit     int
	Search    string
	Status    string
	SortBy    string
	SortOrder string
}

type EmployeeRepository interface {
	Create(ctx context.Context, employee *Employee) error
	GetByID(ctx context.Context, id uuid.UUID) (*Employee, error)
	GetByNoEmployee(ctx context.Context, companyID uuid.UUID, noEmployee string) (*Employee, error)
	CountByCompany(ctx context.Context, companyID uuid.UUID) (int64, error)
	GetList(ctx context.Context, params EmployeeListParams) ([]EmployeeListItem, int64, error)
	Update(ctx context.Context, employee *Employee) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type EmployeeUsecase interface {
	GetList(ctx context.Context, params EmployeeListParams) ([]EmployeeListItem, *PaginationMeta, error)
	GetByID(ctx context.Context, companyID, employeeID uuid.UUID) (*Employee, error)
	Create(ctx context.Context, companyID, userID uuid.UUID, input CreateEmployeeInput) error
	Update(ctx context.Context, companyID, employeeID uuid.UUID, input UpdateEmployeeInput) (*Employee, error)
	Delete(ctx context.Context, companyID, employeeID uuid.UUID) error
}
