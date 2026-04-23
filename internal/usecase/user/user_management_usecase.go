package user

import (
	"context"
	"errors"
	"fmt"
	"time"

	"BE-FINANCE/internal/domain"

	"github.com/google/uuid"
)

type userManagementUsecase struct {
	userRepo        domain.UserRepository
	companyRepo     domain.CompanyRepository
	companyUserRepo domain.CompanyUserRepository
	cryptoSvc       domain.CryptoService
	txManager       domain.TxManager
	timeout         time.Duration
}

func NewUserManagementUsecase(
	ur domain.UserRepository,
	cr domain.CompanyRepository,
	cur domain.CompanyUserRepository,
	cs domain.CryptoService,
	txm domain.TxManager,
	timeout time.Duration,
) domain.UserManagementUsecase {
	return &userManagementUsecase{
		userRepo:        ur,
		companyRepo:     cr,
		companyUserRepo: cur,
		cryptoSvc:       cs,
		txManager:       txm,
		timeout:         timeout,
	}
}

func (u *userManagementUsecase) GetListUser(ctx context.Context, params domain.UserListParams) ([]domain.UserListItem, *domain.PaginationMeta, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	users, total, err := u.userRepo.GetListUser(ctx, params)
	if err != nil {
		return nil, nil, err
	}

	totalPages := int(total) / params.Limit
	if int(total)%params.Limit > 0 {
		totalPages++
	}

	pagination := &domain.PaginationMeta{
		TotalPages:  totalPages,
		TotalRows:   total,
		CurrentPage: params.Page,
		PerPage:     params.Limit,
	}

	return users, pagination, nil
}

func (u *userManagementUsecase) GetByID(ctx context.Context, companyID, userID uuid.UUID) (*domain.UserListItem, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	user, err := u.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	companyUser, err := u.companyUserRepo.GetByUserIDAndCompanyID(ctx, userID, companyID)
	if err != nil {
		if err == domain.ErrNotFound {
			return nil, domain.ErrUnauthorized
		}
		return nil, err
	}

	return &domain.UserListItem{
		ID:         user.ID,
		FullName:   user.FullName,
		Username:   user.Username,
		Email:      user.Email,
		Phone:      user.Phone,
		Address:    user.Address,
		Division:   user.Division,
		Department: user.Department,
		Role:       companyUser.Role,
		Status:     companyUser.Status,
		CreatedAt:  user.CreatedAt,
		UpdatedAt:  user.UpdatedAt,
	}, nil
}

func (u *userManagementUsecase) CreateUser(ctx context.Context, companyID uuid.UUID, input domain.CreateUserInput) error {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	if _, err := u.companyRepo.GetByID(ctx, companyID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrNotFound
		}
		return fmt.Errorf("%w: gagal memeriksa company: %v", domain.ErrInternalServer, err)
	}

	existing, err := u.userRepo.FindByEmail(ctx, input.Email)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return fmt.Errorf("%w: gagal memeriksa email user: %v", domain.ErrInternalServer, err)
	}
	if existing != nil {
		return domain.ErrConflict
	}

	hashedPassword, err := u.cryptoSvc.HashPasswordFromFE(input.Password)
	if err != nil {
		return fmt.Errorf("%w: gagal memproses password: %v", domain.ErrInternalServer, err)
	}

	return u.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		user := &domain.User{
			FullName:     input.FullName,
			Username:     input.Username,
			Email:        input.Email,
			PasswordHash: hashedPassword,
			Phone:        input.Phone,
			Address:      input.Address,
			Division:     input.Division,
			Department:   input.Department,
		}

		if err := u.userRepo.Create(txCtx, user); err != nil {
			return fmt.Errorf("%w: gagal menyimpan user: %v", domain.ErrInternalServer, err)
		}

		cu := &domain.CompanyUser{
			CompanyID: companyID,
			UserID:    user.ID,
			Role:      domain.RoleUser,
			Status:    domain.StatusActive,
		}

		if err := u.companyUserRepo.Create(txCtx, cu); err != nil {
			return fmt.Errorf("%w: gagal menyimpan relasi company user: %v", domain.ErrInternalServer, err)
		}

		return nil
	})
}

func (u *userManagementUsecase) UpdateUser(ctx context.Context, companyID, userID uuid.UUID, input domain.UpdateUserInput) (*domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	user, err := u.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if _, err := u.companyUserRepo.GetByUserIDAndCompanyID(ctx, userID, companyID); err != nil {
		if err == domain.ErrNotFound {
			return nil, domain.ErrUnauthorized
		}
		return nil, err
	}

	if input.Email != nil && *input.Email != "" && *input.Email != user.Email {
		existing, err := u.userRepo.FindByEmail(ctx, *input.Email)
		if err != nil && err != domain.ErrNotFound {
			return nil, domain.ErrInternalServer
		}
		if existing != nil && existing.ID != user.ID {
			return nil, domain.ErrConflict
		}
		user.Email = *input.Email
	}

	if input.Password != nil && *input.Password != "" {
		hashedPassword, err := u.cryptoSvc.HashPasswordFromFE(*input.Password)
		if err != nil {
			return nil, domain.ErrInternalServer
		}
		user.PasswordHash = hashedPassword
	}

	if input.FullName != nil {
		user.FullName = *input.FullName
	}
	if input.Username != nil {
		user.Username = *input.Username
	}
	if input.Phone != nil {
		user.Phone = *input.Phone
	}
	if input.Address != nil {
		user.Address = *input.Address
	}
	if input.Division != nil {
		user.Division = *input.Division
	}
	if input.Department != nil {
		user.Department = *input.Department
	}

	if err := u.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (u *userManagementUsecase) DeleteUser(ctx context.Context, companyID, userID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	if _, err := u.userRepo.GetUserByID(ctx, userID); err != nil {
		return err
	}

	if _, err := u.companyUserRepo.GetByUserIDAndCompanyID(ctx, userID, companyID); err != nil {
		if err == domain.ErrNotFound {
			return domain.ErrUnauthorized
		}
		return err
	}

	return u.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := u.companyUserRepo.DeleteByUserID(txCtx, userID); err != nil && err != domain.ErrNotFound {
			return err
		}

		if err := u.userRepo.Delete(txCtx, userID); err != nil {
			return err
		}

		return nil
	})
}
