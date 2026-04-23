package customer

import (
	"time"

	"github.com/google/uuid"
)

type CustomerResponse struct {
	ID                 uuid.UUID  `json:"id"`
	CodeCustomer       string     `json:"code_customer"`
	Name               string     `json:"name"`
	Type               string     `json:"type,omitempty"`
	Npwp               string     `json:"npwp,omitempty"`
	City               string     `json:"city,omitempty"`
	Address            string     `json:"address,omitempty"`
	ContactPerson      string     `json:"contact_person,omitempty"`
	ContactPersonPhone string     `json:"contact_person_phone,omitempty"`
	Status             string     `json:"status"`
	CreatedBy          uuid.UUID  `json:"created_by"`
	CreatorName        string     `json:"creator_name,omitempty"`
	UpdatedBy          *uuid.UUID `json:"updated_by,omitempty"`
	UpdaterName        string     `json:"updater_name,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type CreateCustomerReq struct {
	Name               string `json:"name" form:"name" validate:"required,max=255"`
	Type               string `json:"type" form:"type"`
	Npwp               string `json:"npwp" form:"npwp"`
	City               string `json:"city" form:"city"`
	Address            string `json:"address" form:"address"`
	ContactPerson      string `json:"contact_person" form:"contact_person"`
	ContactPersonPhone string `json:"contact_person_phone" form:"contact_person_phone"`
}

type UpdateCustomerReq struct {
	Name               *string `json:"name" form:"name" validate:"omitempty,max=255"`
	Type               *string `json:"type" form:"type"`
	Npwp               *string `json:"npwp" form:"npwp"`
	City               *string `json:"city" form:"city"`
	Address            *string `json:"address" form:"address"`
	ContactPerson      *string `json:"contact_person" form:"contact_person"`
	ContactPersonPhone *string `json:"contact_person_phone" form:"contact_person_phone"`
	Status             *string `json:"status" form:"status" validate:"omitempty,oneof=active inactive"`
}
