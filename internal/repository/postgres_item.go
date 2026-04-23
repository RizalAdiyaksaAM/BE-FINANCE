package repository

import (
	"context"

	"BE-FINANCE/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type postgresItemRepository struct {
	db *gorm.DB
}

func NewPostgresItemRepository(db *gorm.DB) domain.ItemRepository {
	return &postgresItemRepository{db}
}

func (r *postgresItemRepository) Create(ctx context.Context, item *domain.Item) error {
	return GetDB(ctx, r.db).Create(item).Error
}

func (r *postgresItemRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Item, error) {
	var item domain.Item
	err := GetDB(ctx, r.db).First(&item, "id = ?", id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &item, nil
}

func (r *postgresItemRepository) CountByCompany(ctx context.Context, companyID uuid.UUID) (int64, error) {
	var count int64
	err := GetDB(ctx, r.db).
		Model(&domain.Item{}).
		Where("company_id = ?", companyID).
		Count(&count).Error
	return count, err
}

func (r *postgresItemRepository) GetList(ctx context.Context, params domain.ItemListParams) ([]domain.ItemListItem, int64, error) {
	var items []domain.ItemListItem
	var total int64

	db := GetDB(ctx, r.db).
		Table("items").
		Joins("LEFT JOIN users AS creator ON creator.id = items.created_by").
		Joins("LEFT JOIN users AS updater ON updater.id = items.updated_by").
		Where("items.company_id = ?", params.CompanyID).
		Where("items.deleted_at IS NULL")

	if params.Search != "" {
		db = db.Where("items.name ILIKE ? OR items.code_item ILIKE ? OR items.description ILIKE ?",
			"%"+params.Search+"%", "%"+params.Search+"%", "%"+params.Search+"%")
	}

	if params.Status != "" {
		db = db.Where("items.status = ?", params.Status)
	}

	if params.Type != "" {
		db = db.Where("items.type = ?", params.Type)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sortColumn := "items.created_at"
	allowedSorts := map[string]string{
		"code_item":  "items.code_item",
		"name":       "items.name",
		"type":       "items.type",
		"status":     "items.status",
		"created_at": "items.created_at",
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
		Select(`items.id, items.code_item, items.name, items.type,
			items.description, items.status,
			items.created_by, creator.full_name AS creator_name,
			items.updated_by, updater.full_name AS updater_name,
			items.created_at, items.updated_at`).
		Order(sortColumn + " " + sortOrder).
		Limit(params.Limit).
		Offset(offset).
		Scan(&items).Error

	return items, total, err
}

func (r *postgresItemRepository) Update(ctx context.Context, item *domain.Item) error {
	return GetDB(ctx, r.db).Save(item).Error
}

func (r *postgresItemRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := GetDB(ctx, r.db).Delete(&domain.Item{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
