package bank

import (
	"time"

	"github.com/google/uuid"
)

type BankResponse struct {
	ID             uuid.UUID  `json:"id"`
	CodeBank       string     `json:"code_bank"`
	AccountNumber  string     `json:"account_number"`
	Name           string     `json:"name"`
	Branch         string     `json:"branch,omitempty"`
	OpenedDate     *time.Time `json:"opened_date,omitempty"`
	Status         string     `json:"status"`
	RejectionNotes string     `json:"rejection_notes,omitempty"`
	CreatedBy      uuid.UUID  `json:"created_by"`
	CreatorName    string     `json:"creator_name,omitempty"`
	ApprovedBy     *uuid.UUID `json:"approved_by,omitempty"`
	ApproverName   string     `json:"approver_name,omitempty"`
	ApprovedAt     *time.Time `json:"approved_at,omitempty"`
	UpdatedBy      *uuid.UUID `json:"updated_by,omitempty"`
	UpdaterName    string     `json:"updater_name,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type CreateBankReq struct {
	AccountNumber string  `json:"account_number" form:"account_number" validate:"required,max=30"`
	Name          string  `json:"name" form:"name" validate:"required,max=255"`
	Branch        string  `json:"branch" form:"branch"`
	OpenedDate    *string `json:"opened_date" form:"opened_date"`
}

type UpdateBankReq struct {
	AccountNumber *string `json:"account_number" form:"account_number" validate:"omitempty,max=30"`
	Name          *string `json:"name" form:"name" validate:"omitempty,max=255"`
	Branch        *string `json:"branch" form:"branch"`
	OpenedDate    *string `json:"opened_date" form:"opened_date"`
}

type RejectBankReq struct {
	RejectionNotes string `json:"rejection_notes" form:"rejection_notes" validate:"required"`
}

type SetActiveBankReq struct {
	Active bool `json:"active" form:"active"`
}
