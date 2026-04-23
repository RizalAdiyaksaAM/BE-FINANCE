package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Report position constants
const (
	ReportBalanceSheet    = "balance_sheet"
	ReportIncomeStatement = "income_statement"
)

// Account group → report position mapping
var AccountGroupReport = map[int]string{
	1: ReportBalanceSheet,    // AKTIVA
	2: ReportBalanceSheet,    // PASIVA HUTANG
	3: ReportBalanceSheet,    // PASIVA MODAL
	4: ReportIncomeStatement, // PENDAPATAN
	5: ReportIncomeStatement, // BIAYA ATAS PENDAPATAN
	6: ReportIncomeStatement, // BIAYA ADMINISTRASI DAN UMUM
	7: ReportIncomeStatement, // PENDAPATAN LAIN LAIN
	8: ReportIncomeStatement, // BIAYA LAIN LAIN
}

// Account group labels
var AccountGroupLabel = map[int]string{
	1: "AKTIVA",
	2: "PASIVA HUTANG",
	3: "PASIVA MODAL",
	4: "PENDAPATAN",
	5: "BIAYA ATAS PENDAPATAN",
	6: "BIAYA ADMINISTRASI DAN UMUM",
	7: "PENDAPATAN LAIN LAIN",
	8: "BIAYA LAIN LAIN",
}

type COA struct {
	ID             uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CompanyID      uuid.UUID      `gorm:"type:uuid;not null;index" json:"company_id"`
	AccountCode    string         `gorm:"type:varchar(9);not null;uniqueIndex:ux_company_account_code,priority:2" json:"account_code"`
	AccountName    string         `gorm:"type:varchar(50);not null" json:"account_name"`
	AccountGroup   int            `gorm:"type:smallint;not null" json:"account_group"`
	ReportPosition string         `gorm:"type:varchar(20);not null" json:"report_position"`
	IsLocked       bool           `gorm:"type:bool;default:false" json:"is_locked"`
	Notes          string         `gorm:"type:text" json:"notes,omitempty"`
	CreatedBy      uuid.UUID      `gorm:"type:uuid;not null" json:"created_by"`
	UpdatedBy      *uuid.UUID     `gorm:"type:uuid" json:"updated_by,omitempty"`
	CreatedAt      time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

func (COA) TableName() string {
	return "coa"
}

type COAListItem struct {
	ID             uuid.UUID  `json:"id"`
	AccountCode    string     `json:"account_code"`
	AccountName    string     `json:"account_name"`
	AccountGroup   int        `json:"account_group"`
	ReportPosition string     `json:"report_position"`
	IsLocked       bool       `json:"is_locked"`
	Notes          string     `json:"notes"`
	CreatedBy      uuid.UUID  `json:"created_by"`
	CreatorName    string     `json:"creator_name"`
	UpdatedBy      *uuid.UUID `json:"updated_by,omitempty"`
	UpdaterName    string     `json:"updater_name,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type CreateCOAInput struct {
	AccountGroup int
	SubGroup1    string
	SubGroup2    string
	AccountName  string
	Notes        string
}

type UpdateCOAInput struct {
	AccountName *string
	Notes       *string
	IsLocked    *bool
}

type COAListParams struct {
	CompanyID      uuid.UUID
	Page           int
	Limit          int
	Search         string
	AccountGroup   int
	ReportPosition string
	IsLocked       *bool
	SortBy         string
	SortOrder      string
}

type COARepository interface {
	Create(ctx context.Context, coa *COA) error
	GetByID(ctx context.Context, id uuid.UUID) (*COA, error)
	GetByAccountCode(ctx context.Context, companyID uuid.UUID, code string) (*COA, error)
	CountByPrefix(ctx context.Context, companyID uuid.UUID, prefix string) (int64, error)
	GetList(ctx context.Context, params COAListParams) ([]COAListItem, int64, error)
	Update(ctx context.Context, coa *COA) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type COALabelFilter struct {
	AccountGroup   int
	SubGroup1      string
	ReportPosition string
}

type COAUsecase interface {
	Create(ctx context.Context, companyID, userID uuid.UUID, input CreateCOAInput) error
	GetByID(ctx context.Context, companyID, coaID uuid.UUID) (*COA, error)
	GetList(ctx context.Context, params COAListParams) ([]COAListItem, *PaginationMeta, error)
	GetLabels(filter COALabelFilter) *COALabelsResponse
	Update(ctx context.Context, companyID, coaID, userID uuid.UUID, input UpdateCOAInput) (*COA, error)
	Delete(ctx context.Context, companyID, coaID uuid.UUID) error
}
