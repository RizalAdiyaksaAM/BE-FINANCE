package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type UserAuth struct {
	ID        int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	AuthUUID  string     `gorm:"type:varchar(255);not null;uniqueIndex" json:"auth_uuid"`
	ExpiresIn int64      `gorm:"not null" json:"expires_in"`
	LastLogin *time.Time `json:"last_login,omitempty"`
	CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`
}

func (UserAuth) TableName() string {
	return "users_auths"
}

type UserAuthRepository interface {
	Create(ctx context.Context, userAuth *UserAuth) error
	GetByAuthUUID(ctx context.Context, authUUID string) (*UserAuth, error)
	DeleteByAuthUUID(ctx context.Context, authUUID string) error
}
