package employee

import (
	"time"

	"github.com/google/uuid"
)

type EmployeeResponse struct {
	ID           uuid.UUID `json:"id"`
	NoEmployee   string    `json:"no_employee"`
	FullName     string    `json:"full_name"`
	Phone        string    `json:"phone,omitempty"`
	FamilyCardNo string    `json:"family_card_no,omitempty"`
	NationalIDNo string    `json:"national_id_no,omitempty"`
	NpwpNo       string    `json:"npwp_no,omitempty"`
	SpouseName   string    `json:"spouse_name,omitempty"`
	SpousePhone  string    `json:"spouse_phone,omitempty"`
	TaxStatus    string    `json:"tax_status,omitempty"`
	Address      string    `json:"address,omitempty"`
	Status       string    `json:"status"`
	Description  string    `json:"description,omitempty"`
	CreatedBy    uuid.UUID `json:"created_by"`
	CreatorName  string    `json:"creator_name,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateEmployeeReq struct {
	FullName     string `json:"full_name" form:"full_name" validate:"required"`
	Phone        string `json:"phone" form:"phone"`
	FamilyCardNo string `json:"family_card_no" form:"family_card_no"`
	NationalIDNo string `json:"national_id_no" form:"national_id_no"`
	NpwpNo       string `json:"npwp_no" form:"npwp_no"`
	SpouseName   string `json:"spouse_name" form:"spouse_name"`
	SpousePhone  string `json:"spouse_phone" form:"spouse_phone"`
	TaxStatus    string `json:"tax_status" form:"tax_status"`
	Address      string `json:"address" form:"address"`
	Description  string `json:"description" form:"description"`
}

type UpdateEmployeeReq struct {
	FullName     *string `json:"full_name" form:"full_name"`
	Phone        *string `json:"phone" form:"phone"`
	FamilyCardNo *string `json:"family_card_no" form:"family_card_no"`
	NationalIDNo *string `json:"national_id_no" form:"national_id_no"`
	NpwpNo       *string `json:"npwp_no" form:"npwp_no"`
	SpouseName   *string `json:"spouse_name" form:"spouse_name"`
	SpousePhone  *string `json:"spouse_phone" form:"spouse_phone"`
	TaxStatus    *string `json:"tax_status" form:"tax_status"`
	Address      *string `json:"address" form:"address"`
	Description  *string `json:"description" form:"description"`
}
