package repository

import (
	"context"
	"errors"

	"BE-FINANCE/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type postgresUserRepository struct {
	db *gorm.DB
}

func NewPostgresUserRepository(db *gorm.DB) domain.UserRepository {
	return &postgresUserRepository{db}
}

func (r *postgresUserRepository) Create(ctx context.Context, user *domain.User) error {
	return GetDB(ctx, r.db).Create(user).Error
}

func (r *postgresUserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	err := GetDB(ctx, r.db).Where("email = ?", email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *postgresUserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	var user domain.User
	err := GetDB(ctx, r.db).First(&user, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *postgresUserRepository) GetListUser(ctx context.Context, params domain.UserListParams) ([]domain.UserListItem, int64, error) {
	var users []domain.UserListItem
	var total int64

	db := GetDB(ctx, r.db).
		Table("users").
		Joins("JOIN company_users ON company_users.user_id = users.id").
		Where("company_users.company_id = ?", params.CompanyID).
		Where("users.deleted_at IS NULL")

	// search → hanya full_name (ILIKE untuk case-insensitive)
	if params.Search != "" {
		db = db.Where("users.full_name ILIKE ?", "%"+params.Search+"%")
	}

	// filter exact per kolom
	if params.Division != "" {
		db = db.Where("users.division ILIKE ?", "%"+params.Division+"%")
	}
	if params.Department != "" {
		db = db.Where("users.department ILIKE ?", "%"+params.Department+"%")
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// sorting — whitelist kolom yang boleh di-sort
	sortColumn := "users.created_at"
	allowedSorts := map[string]string{
		"full_name":  "users.full_name",
		"email":      "users.email",
		"division":   "users.division",
		"department": "users.department",
		"created_at": "users.created_at",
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
		Select("users.id, users.full_name, users.username, users.email, users.phone, users.address, users.division, users.department, users.created_at, users.updated_at, company_users.role, company_users.status").
		Order(sortColumn + " " + sortOrder).
		Limit(params.Limit).
		Offset(offset).
		Scan(&users).Error

	return users, total, err
}

func (r *postgresUserRepository) Update(ctx context.Context, user *domain.User) error {
	return GetDB(ctx, r.db).Save(user).Error
}

func (r *postgresUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := GetDB(ctx, r.db).Delete(&domain.User{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
