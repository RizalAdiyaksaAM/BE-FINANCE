package repository

import (
	"context"

	"BE-FINANCE/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type postgresCOARepository struct {
	db *gorm.DB
}

func NewPostgresCOARepository(db *gorm.DB) domain.COARepository {
	return &postgresCOARepository{db}
}

func (r *postgresCOARepository) Create(ctx context.Context, coa *domain.COA) error {
	return GetDB(ctx, r.db).Create(coa).Error
}

func (r *postgresCOARepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.COA, error) {
	var coa domain.COA
	err := GetDB(ctx, r.db).First(&coa, "id = ?", id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &coa, nil
}

func (r *postgresCOARepository) GetByAccountCode(ctx context.Context, companyID uuid.UUID, code string) (*domain.COA, error) {
	var coa domain.COA
	err := GetDB(ctx, r.db).
		Where("company_id = ? AND account_code = ?", companyID, code).
		First(&coa).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &coa, nil
}

func (r *postgresCOARepository) CountByPrefix(ctx context.Context, companyID uuid.UUID, prefix string) (int64, error) {
	var count int64
	err := GetDB(ctx, r.db).
		Model(&domain.COA{}).
		Where("company_id = ? AND account_code LIKE ?", companyID, prefix+"%").
		Count(&count).Error
	return count, err
}

func (r *postgresCOARepository) GetList(ctx context.Context, params domain.COAListParams) ([]domain.COAListItem, int64, error) {
	var items []domain.COAListItem
	var total int64

	db := GetDB(ctx, r.db).
		Table("coa").
		Joins("LEFT JOIN users AS creator ON creator.id = coa.created_by").
		Joins("LEFT JOIN users AS updater ON updater.id = coa.updated_by").
		Where("coa.company_id = ?", params.CompanyID).
		Where("coa.deleted_at IS NULL")

	if params.Search != "" {
		db = db.Where("coa.account_name ILIKE ? OR coa.account_code ILIKE ?",
			"%"+params.Search+"%", "%"+params.Search+"%")
	}

	if params.AccountGroup > 0 {
		db = db.Where("coa.account_group = ?", params.AccountGroup)
	}

	if params.ReportPosition != "" {
		db = db.Where("coa.report_position = ?", params.ReportPosition)
	}

	if params.IsLocked != nil {
		db = db.Where("coa.is_locked = ?", *params.IsLocked)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sortColumn := "coa.account_code"
	allowedSorts := map[string]string{
		"account_code":  "coa.account_code",
		"account_name":  "coa.account_name",
		"account_group": "coa.account_group",
		"created_at":    "coa.created_at",
	}
	if col, ok := allowedSorts[params.SortBy]; ok {
		sortColumn = col
	}

	sortOrder := "asc"
	if params.SortOrder == "desc" {
		sortOrder = "desc"
	}

	offset := (params.Page - 1) * params.Limit

	err := db.
		Select(`coa.id, coa.account_code, coa.account_name, coa.account_group,
			coa.report_position, coa.is_locked, coa.notes,
			coa.created_by, creator.full_name AS creator_name,
			coa.updated_by, updater.full_name AS updater_name,
			coa.created_at, coa.updated_at`).
		Order(sortColumn + " " + sortOrder).
		Limit(params.Limit).
		Offset(offset).
		Scan(&items).Error

	return items, total, err
}

func (r *postgresCOARepository) Update(ctx context.Context, coa *domain.COA) error {
	return GetDB(ctx, r.db).Save(coa).Error
}

func (r *postgresCOARepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := GetDB(ctx, r.db).Delete(&domain.COA{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
