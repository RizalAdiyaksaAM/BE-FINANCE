package coa

import (
	"time"

	"github.com/google/uuid"
)

type COAResponse struct {
	ID             uuid.UUID  `json:"id"`
	AccountCode    string     `json:"account_code"`
	AccountName    string     `json:"account_name"`
	AccountGroup   int        `json:"account_group"`
	ReportPosition string     `json:"report_position"`
	IsLocked       bool       `json:"is_locked"`
	Notes          string     `json:"notes,omitempty"`
	CreatedBy      uuid.UUID  `json:"created_by"`
	CreatorName    string     `json:"creator_name,omitempty"`
	UpdatedBy      *uuid.UUID `json:"updated_by,omitempty"`
	UpdaterName    string     `json:"updater_name,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type CreateCOAReq struct {
	AccountGroup int    `json:"account_group" form:"account_group" validate:"required,min=1,max=8"`
	SubGroup1    string `json:"sub_group_1" form:"sub_group_1" validate:"required,len=2"`
	SubGroup2    string `json:"sub_group_2" form:"sub_group_2" validate:"required,len=2"`
	AccountName  string `json:"account_name" form:"account_name" validate:"required,max=50"`
	Notes        string `json:"notes" form:"notes"`
}

type UpdateCOAReq struct {
	AccountName *string `json:"account_name" form:"account_name" validate:"omitempty,max=50"`
	Notes       *string `json:"notes" form:"notes"`
	IsLocked    *bool   `json:"is_locked" form:"is_locked"`
}
