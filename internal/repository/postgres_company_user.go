package repository

import (
	"context"

	"BE-FINANCE/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type postgresCompanyUserRepository struct {
	db *gorm.DB
}

func NewPostgresCompanyUserRepository(db *gorm.DB) domain.CompanyUserRepository {
	return &postgresCompanyUserRepository{db}
}

func (r *postgresCompanyUserRepository) Create(ctx context.Context, cu *domain.CompanyUser) error {
	return GetDB(ctx, r.db).Create(cu).Error
}

func (r *postgresCompanyUserRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.CompanyUser, error) {
	var cu domain.CompanyUser
	err := GetDB(ctx, r.db).Where("user_id = ?", userID).First(&cu).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &cu, nil
}

func (r *postgresCompanyUserRepository) GetByUserIDAndCompanyID(ctx context.Context, userID, companyID uuid.UUID) (*domain.CompanyUser, error) {
	var cu domain.CompanyUser
	err := GetDB(ctx, r.db).Where("user_id = ? AND company_id = ?", userID, companyID).First(&cu).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &cu, nil
}

func (r *postgresCompanyUserRepository) DeleteByUserID(ctx context.Context, userID uuid.UUID) error {
	result := GetDB(ctx, r.db).Where("user_id = ?", userID).Delete(&domain.CompanyUser{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
