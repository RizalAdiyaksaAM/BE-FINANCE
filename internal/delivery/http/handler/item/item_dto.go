package item

import (
	"time"

	"github.com/google/uuid"
)

type ItemResponse struct {
	ID          uuid.UUID  `json:"id"`
	CodeItem    string     `json:"code_item"`
	Name        string     `json:"name"`
	Type        string     `json:"type,omitempty"`
	Description string     `json:"description,omitempty"`
	Status      string     `json:"status"`
	CreatedBy   uuid.UUID  `json:"created_by"`
	CreatorName string     `json:"creator_name,omitempty"`
	UpdatedBy   *uuid.UUID `json:"updated_by,omitempty"`
	UpdaterName string     `json:"updater_name,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type CreateItemReq struct {
	Name        string `json:"name" form:"name" validate:"required,max=255"`
	Type        string `json:"type" form:"type"`
	Description string `json:"description" form:"description"`
}

type UpdateItemReq struct {
	Name        *string `json:"name" form:"name" validate:"omitempty,max=255"`
	Type        *string `json:"type" form:"type"`
	Description *string `json:"description" form:"description"`
	Status      *string `json:"status" form:"status" validate:"omitempty,oneof=active inactive"`
}
