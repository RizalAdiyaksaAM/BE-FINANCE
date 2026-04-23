package repository

import (
	"context"

	"BE-FINANCE/internal/domain"

	"gorm.io/gorm"
)

type postgresUserAuthRepository struct {
	db *gorm.DB
}

func NewPostgresUserAuthRepository(db *gorm.DB) domain.UserAuthRepository {
	return &postgresUserAuthRepository{db}
}

func (r *postgresUserAuthRepository) Create(ctx context.Context, userAuth *domain.UserAuth) error {
	return GetDB(ctx, r.db).Create(userAuth).Error
}

func (r *postgresUserAuthRepository) GetByAuthUUID(ctx context.Context, authUUID string) (*domain.UserAuth, error) {
	var ua domain.UserAuth
	err := GetDB(ctx, r.db).Where("auth_uuid = ?", authUUID).First(&ua).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &ua, nil
}

func (r *postgresUserAuthRepository) DeleteByAuthUUID(ctx context.Context, authUUID string) error {
	result := GetDB(ctx, r.db).Where("auth_uuid = ?", authUUID).Delete(&domain.UserAuth{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
