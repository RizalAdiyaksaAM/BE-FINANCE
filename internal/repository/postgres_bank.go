package repository

import (
	"context"

	"BE-FINANCE/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type postgresBankRepository struct {
	db *gorm.DB
}

func NewPostgresBankRepository(db *gorm.DB) domain.BankRepository {
	return &postgresBankRepository{db}
}

func (r *postgresBankRepository) Create(ctx context.Context, bank *domain.Bank) error {
	return GetDB(ctx, r.db).Create(bank).Error
}

func (r *postgresBankRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Bank, error) {
	var bank domain.Bank
	err := GetDB(ctx, r.db).First(&bank, "id = ?", id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &bank, nil
}

func (r *postgresBankRepository) CountByCompany(ctx context.Context, companyID uuid.UUID) (int64, error) {
	var count int64
	err := GetDB(ctx, r.db).
		Model(&domain.Bank{}).
		Where("company_id = ?", companyID).
		Count(&count).Error
	return count, err
}

func (r *postgresBankRepository) GetList(ctx context.Context, params domain.BankListParams) ([]domain.BankListItem, int64, error) {
	var items []domain.BankListItem
	var total int64

	db := GetDB(ctx, r.db).
		Table("banks").
		Joins("LEFT JOIN users AS creator ON creator.id = banks.created_by").
		Joins("LEFT JOIN users AS approver ON approver.id = banks.approved_by").
		Joins("LEFT JOIN users AS updater ON updater.id = banks.updated_by").
		Where("banks.company_id = ?", params.CompanyID).
		Where("banks.deleted_at IS NULL")

	if params.Search != "" {
		db = db.Where("banks.name ILIKE ? OR banks.code_bank ILIKE ? OR banks.account_number ILIKE ? OR banks.branch ILIKE ?",
			"%"+params.Search+"%", "%"+params.Search+"%", "%"+params.Search+"%", "%"+params.Search+"%")
	}

	if params.Status != "" {
		db = db.Where("banks.status = ?", params.Status)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sortColumn := "banks.created_at"
	allowedSorts := map[string]string{
		"code_bank":      "banks.code_bank",
		"name":           "banks.name",
		"account_number": "banks.account_number",
		"branch":         "banks.branch",
		"status":         "banks.status",
		"opened_date":    "banks.opened_date",
		"created_at":     "banks.created_at",
		"approved_at":    "banks.approved_at",
	}
	if col, ok := allowedSorts[params.SortBy]; ok {
		sortColumn = col
	}

	sortOrder := "desc"
	if params.SortOrder == "asc" {
		sortOrder = "asc"
	}

	offset := (params.Page - 1) * params.Limit

	err := db.
		Select(`banks.id, banks.code_bank, banks.account_number, banks.name,
			banks.branch, banks.opened_date, banks.status, banks.rejection_notes,
			banks.created_by, creator.full_name AS creator_name,
			banks.approved_by, approver.full_name AS approver_name, banks.approved_at,
			banks.updated_by, updater.full_name AS updater_name,
			banks.created_at, banks.updated_at`).
		Order(sortColumn + " " + sortOrder).
		Limit(params.Limit).
		Offset(offset).
		Scan(&items).Error

	return items, total, err
}

func (r *postgresBankRepository) Update(ctx context.Context, bank *domain.Bank) error {
	return GetDB(ctx, r.db).Save(bank).Error
}

func (r *postgresBankRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := GetDB(ctx, r.db).Delete(&domain.Bank{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
