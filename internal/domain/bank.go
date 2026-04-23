package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	BankStatusPending  = "pending"
	BankStatusApproved = "approved"
	BankStatusRejected = "rejected"
	BankStatusInactive = "inactive"
)

type Bank struct {
	ID             uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CompanyID      uuid.UUID      `gorm:"type:uuid;not null;index" json:"company_id"`
	CodeBank       string         `gorm:"type:varchar(10);not null;uniqueIndex:ux_company_bank_code,priority:2" json:"code_bank"`
	AccountNumber  string         `gorm:"type:varchar(30);not null" json:"account_number"`
	Name           string         `gorm:"type:varchar(255);not null" json:"name"`
	Branch         string         `gorm:"type:varchar(255)" json:"branch,omitempty"`
	OpenedDate     *time.Time     `gorm:"type:date" json:"opened_date,omitempty"`
	Status         string         `gorm:"type:varchar(20);default:'pending'" json:"status"`
	RejectionNotes string         `gorm:"type:text" json:"rejection_notes,omitempty"`
	CreatedBy      uuid.UUID      `gorm:"type:uuid;not null" json:"created_by"`
	ApprovedBy     *uuid.UUID     `gorm:"type:uuid" json:"approved_by,omitempty"`
	ApprovedAt     *time.Time     `json:"approved_at,omitempty"`
	UpdatedBy      *uuid.UUID     `gorm:"type:uuid" json:"updated_by,omitempty"`
	CreatedAt      time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

func (Bank) TableName() string {
	return "banks"
}

type BankListItem struct {
	ID             uuid.UUID  `json:"id"`
	CodeBank       string     `json:"code_bank"`
	AccountNumber  string     `json:"account_number"`
	Name           string     `json:"name"`
	Branch         string     `json:"branch"`
	OpenedDate     *time.Time `json:"opened_date,omitempty"`
	Status         string     `json:"status"`
	RejectionNotes string     `json:"rejection_notes,omitempty"`
	CreatedBy      uuid.UUID  `json:"created_by"`
	CreatorName    string     `json:"creator_name"`
	ApprovedBy     *uuid.UUID `json:"approved_by,omitempty"`
	ApproverName   string     `json:"approver_name,omitempty"`
	ApprovedAt     *time.Time `json:"approved_at,omitempty"`
	UpdatedBy      *uuid.UUID `json:"updated_by,omitempty"`
	UpdaterName    string     `json:"updater_name,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type CreateBankInput struct {
	AccountNumber string
	Name          string
	Branch        string
	OpenedDate    *time.Time
}

type UpdateBankInput struct {
	AccountNumber *string
	Name          *string
	Branch        *string
	OpenedDate    *time.Time
}

type RejectBankInput struct {
	RejectionNotes string
}

type BankListParams struct {
	CompanyID uuid.UUID
	Page      int
	Limit     int
	Search    string
	Status    string
	SortBy    string
	SortOrder string
}

type BankRepository interface {
	Create(ctx context.Context, bank *Bank) error
	GetByID(ctx context.Context, id uuid.UUID) (*Bank, error)
	CountByCompany(ctx context.Context, companyID uuid.UUID) (int64, error)
	GetList(ctx context.Context, params BankListParams) ([]BankListItem, int64, error)
	Update(ctx context.Context, bank *Bank) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type BankUsecase interface {
	Create(ctx context.Context, companyID, userID uuid.UUID, input CreateBankInput) error
	GetByID(ctx context.Context, companyID, bankID uuid.UUID) (*Bank, error)
	GetList(ctx context.Context, params BankListParams) ([]BankListItem, *PaginationMeta, error)
	Update(ctx context.Context, companyID, bankID, userID uuid.UUID, input UpdateBankInput) (*Bank, error)
	Approve(ctx context.Context, companyID, bankID, userID uuid.UUID) (*Bank, error)
	Reject(ctx context.Context, companyID, bankID, userID uuid.UUID, input RejectBankInput) (*Bank, error)
	SetActive(ctx context.Context, companyID, bankID, userID uuid.UUID, active bool) (*Bank, error)
	Delete(ctx context.Context, companyID, bankID uuid.UUID) error
}
