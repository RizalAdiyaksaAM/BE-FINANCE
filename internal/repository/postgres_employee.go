package repository

import (
	"context"

	"BE-FINANCE/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type postgresEmployeeRepository struct {
	db *gorm.DB
}

func NewPostgresEmployeeRepository(db *gorm.DB) domain.EmployeeRepository {
	return &postgresEmployeeRepository{db}
}

func (r *postgresEmployeeRepository) Create(ctx context.Context, employee *domain.Employee) error {
	return GetDB(ctx, r.db).Create(employee).Error
}

func (r *postgresEmployeeRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Employee, error) {
	var employee domain.Employee
	err := GetDB(ctx, r.db).First(&employee, "id = ?", id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &employee, nil
}

func (r *postgresEmployeeRepository) GetByNoEmployee(ctx context.Context, companyID uuid.UUID, noEmployee string) (*domain.Employee, error) {
	var employee domain.Employee
	err := GetDB(ctx, r.db).
		Where("company_id = ? AND no_employee = ?", companyID, noEmployee).
		First(&employee).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &employee, nil
}

func (r *postgresEmployeeRepository) CountByCompany(ctx context.Context, companyID uuid.UUID) (int64, error) {
	var count int64
	err := GetDB(ctx, r.db).
		Model(&domain.Employee{}).
		Where("company_id = ?", companyID).
		Count(&count).Error
	return count, err
}

func (r *postgresEmployeeRepository) GetList(ctx context.Context, params domain.EmployeeListParams) ([]domain.EmployeeListItem, int64, error) {
	var employees []domain.EmployeeListItem
	var total int64

	db := GetDB(ctx, r.db).
		Table("employees").
		Joins("LEFT JOIN users ON users.id = employees.created_by").
		Where("employees.company_id = ?", params.CompanyID).
		Where("employees.deleted_at IS NULL")

	if params.Search != "" {
		db = db.Where("employees.full_name ILIKE ?", "%"+params.Search+"%")
	}

	if params.Status != "" {
		db = db.Where("employees.status = ?", params.Status)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sortColumn := "employees.created_at"
	allowedSorts := map[string]string{
		"no_employee": "employees.no_employee",
		"full_name":   "employees.full_name",
		"status":      "employees.status",
		"tax_status":  "employees.tax_status",
		"created_at":  "employees.created_at",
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
		Select(`employees.id, employees.no_employee, employees.full_name, employees.phone, 
			employees.family_card_no, employees.national_id_no, employees.npwp_no,
			employees.spouse_name, employees.spouse_phone, employees.tax_status,
			employees.address, employees.status, employees.description,
			employees.created_by, users.full_name as creator_name,
			employees.created_at, employees.updated_at`).
		Order(sortColumn + " " + sortOrder).
		Limit(params.Limit).
		Offset(offset).
		Scan(&employees).Error

	return employees, total, err
}

func (r *postgresEmployeeRepository) Update(ctx context.Context, employee *domain.Employee) error {
	return GetDB(ctx, r.db).Save(employee).Error
}

func (r *postgresEmployeeRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := GetDB(ctx, r.db).Delete(&domain.Employee{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
