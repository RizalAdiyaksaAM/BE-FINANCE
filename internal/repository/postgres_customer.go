package repository

import (
	"context"

	"BE-FINANCE/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type postgresCustomerRepository struct {
	db *gorm.DB
}

func NewPostgresCustomerRepository(db *gorm.DB) domain.CustomerRepository {
	return &postgresCustomerRepository{db}
}

func (r *postgresCustomerRepository) Create(ctx context.Context, customer *domain.Customer) error {
	return GetDB(ctx, r.db).Create(customer).Error
}

func (r *postgresCustomerRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Customer, error) {
	var customer domain.Customer
	err := GetDB(ctx, r.db).First(&customer, "id = ?", id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &customer, nil
}

func (r *postgresCustomerRepository) CountByCompany(ctx context.Context, companyID uuid.UUID) (int64, error) {
	var count int64
	err := GetDB(ctx, r.db).
		Model(&domain.Customer{}).
		Where("company_id = ?", companyID).
		Count(&count).Error
	return count, err
}

func (r *postgresCustomerRepository) GetList(ctx context.Context, params domain.CustomerListParams) ([]domain.CustomerListItem, int64, error) {
	var items []domain.CustomerListItem
	var total int64

	db := GetDB(ctx, r.db).
		Table("customers").
		Joins("LEFT JOIN users AS creator ON creator.id = customers.created_by").
		Joins("LEFT JOIN users AS updater ON updater.id = customers.updated_by").
		Where("customers.company_id = ?", params.CompanyID).
		Where("customers.deleted_at IS NULL")

	if params.Search != "" {
		db = db.Where("customers.name ILIKE ? OR customers.code_customer ILIKE ? OR customers.contact_person ILIKE ?",
			"%"+params.Search+"%", "%"+params.Search+"%", "%"+params.Search+"%")
	}

	if params.Status != "" {
		db = db.Where("customers.status = ?", params.Status)
	}

	if params.Type != "" {
		db = db.Where("customers.type = ?", params.Type)
	}

	if params.City != "" {
		db = db.Where("customers.city ILIKE ?", "%"+params.City+"%")
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sortColumn := "customers.created_at"
	allowedSorts := map[string]string{
		"code_customer":  "customers.code_customer",
		"name":           "customers.name",
		"type":           "customers.type",
		"city":           "customers.city",
		"status":         "customers.status",
		"contact_person": "customers.contact_person",
		"created_at":     "customers.created_at",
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
		Select(`customers.id, customers.code_customer, customers.name, customers.type,
			customers.npwp, customers.city, customers.address,
			customers.contact_person, customers.contact_person_phone,
			customers.status,
			customers.created_by, creator.full_name AS creator_name,
			customers.updated_by, updater.full_name AS updater_name,
			customers.created_at, customers.updated_at`).
		Order(sortColumn + " " + sortOrder).
		Limit(params.Limit).
		Offset(offset).
		Scan(&items).Error

	return items, total, err
}

func (r *postgresCustomerRepository) Update(ctx context.Context, customer *domain.Customer) error {
	return GetDB(ctx, r.db).Save(customer).Error
}

func (r *postgresCustomerRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := GetDB(ctx, r.db).Delete(&domain.Customer{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
