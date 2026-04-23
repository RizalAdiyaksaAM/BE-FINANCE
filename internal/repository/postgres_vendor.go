package repository

import (
	"context"

	"BE-FINANCE/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type postgresVendorRepository struct {
	db *gorm.DB
}

func NewPostgresVendorRepository(db *gorm.DB) domain.VendorRepository {
	return &postgresVendorRepository{db}
}

func (r *postgresVendorRepository) Create(ctx context.Context, vendor *domain.Vendor) error {
	return GetDB(ctx, r.db).Create(vendor).Error
}

func (r *postgresVendorRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Vendor, error) {
	var vendor domain.Vendor
	err := GetDB(ctx, r.db).First(&vendor, "id = ?", id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &vendor, nil
}

func (r *postgresVendorRepository) CountByCompany(ctx context.Context, companyID uuid.UUID) (int64, error) {
	var count int64
	err := GetDB(ctx, r.db).
		Model(&domain.Vendor{}).
		Where("company_id = ?", companyID).
		Count(&count).Error
	return count, err
}

func (r *postgresVendorRepository) GetList(ctx context.Context, params domain.VendorListParams) ([]domain.VendorListItem, int64, error) {
	var items []domain.VendorListItem
	var total int64

	db := GetDB(ctx, r.db).
		Table("vendors").
		Joins("LEFT JOIN users AS creator ON creator.id = vendors.created_by").
		Joins("LEFT JOIN users AS updater ON updater.id = vendors.updated_by").
		Where("vendors.company_id = ?", params.CompanyID).
		Where("vendors.deleted_at IS NULL")

	if params.Search != "" {
		db = db.Where("vendors.name ILIKE ? OR vendors.code_vendor ILIKE ? OR vendors.contact_person ILIKE ?",
			"%"+params.Search+"%", "%"+params.Search+"%", "%"+params.Search+"%")
	}

	if params.Status != "" {
		db = db.Where("vendors.status = ?", params.Status)
	}

	if params.City != "" {
		db = db.Where("vendors.city ILIKE ?", "%"+params.City+"%")
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sortColumn := "vendors.created_at"
	allowedSorts := map[string]string{
		"code_vendor":    "vendors.code_vendor",
		"name":           "vendors.name",
		"city":           "vendors.city",
		"status":         "vendors.status",
		"contact_person": "vendors.contact_person",
		"created_at":     "vendors.created_at",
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
		Select(`vendors.id, vendors.code_vendor, vendors.name, vendors.npwp,
			vendors.city, vendors.address, vendors.contact_person, vendors.contact_person_phone,
			vendors.status,
			vendors.created_by, creator.full_name AS creator_name,
			vendors.updated_by, updater.full_name AS updater_name,
			vendors.created_at, vendors.updated_at`).
		Order(sortColumn + " " + sortOrder).
		Limit(params.Limit).
		Offset(offset).
		Scan(&items).Error

	return items, total, err
}

func (r *postgresVendorRepository) Update(ctx context.Context, vendor *domain.Vendor) error {
	return GetDB(ctx, r.db).Save(vendor).Error
}

func (r *postgresVendorRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := GetDB(ctx, r.db).Delete(&domain.Vendor{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
