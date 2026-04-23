package user

import (
	"time"

	"github.com/google/uuid"
)

type UserResponse struct {
	ID         uuid.UUID `json:"id"`
	FullName   string    `json:"full_name"`
	Username   string    `json:"username"`
	Email      string    `json:"email"`
	Phone      string    `json:"phone,omitempty"`
	Address    string    `json:"address,omitempty"`
	Division   string    `json:"division,omitempty"`
	Department string    `json:"department,omitempty"`
	Role       string    `json:"role"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type CreateUserReq struct {
	FullName   string `json:"full_name" form:"full_name" validate:"required"`
	Username   string `json:"username" form:"username" validate:"required"`
	Email      string `json:"email" form:"email" validate:"required,email"`
	Password   string `json:"password" form:"password" validate:"required,min=6"`
	Phone      string `json:"phone" form:"phone"`
	Address    string `json:"address" form:"address"`
	Division   string `json:"division" form:"division"`
	Department string `json:"department" form:"department"`
}

type UpdateUserReq struct {
	FullName   *string `json:"full_name" form:"full_name"`
	Username   *string `json:"username" form:"username"`
	Email      *string `json:"email" form:"email"`
	Password   *string `json:"password" form:"password"`
	Phone      *string `json:"phone" form:"phone"`
	Address    *string `json:"address" form:"address"`
	Division   *string `json:"division" form:"division"`
	Department *string `json:"department" form:"department"`
}
