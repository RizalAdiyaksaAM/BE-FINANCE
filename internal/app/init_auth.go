package app

import (
	"time"

	"BE-FINANCE/internal/domain"
	"BE-FINANCE/internal/infrastructure/auth"
	"BE-FINANCE/internal/infrastructure/config"
	"BE-FINANCE/internal/infrastructure/helper"
	"BE-FINANCE/internal/repository"
	authUsecase "BE-FINANCE/internal/usecase/auth"

	"gorm.io/gorm"
)

type Repositories struct {
	User        domain.UserRepository
	Company     domain.CompanyRepository
	CompanyUser domain.CompanyUserRepository
	Auth        domain.UserAuthRepository
	Employee    domain.EmployeeRepository
	COA         domain.COARepository
	Vendor      domain.VendorRepository
	Customer    domain.CustomerRepository
	Item        domain.ItemRepository
	Bank        domain.BankRepository
	TxManager   domain.TxManager
}

func InitRepositories(db *gorm.DB) *Repositories {
	return &Repositories{
		User:        repository.NewPostgresUserRepository(db),
		Company:     repository.NewPostgresCompanyRepository(db),
		CompanyUser: repository.NewPostgresCompanyUserRepository(db),
		Auth:        repository.NewPostgresUserAuthRepository(db),
		Employee:    repository.NewPostgresEmployeeRepository(db),
		COA:         repository.NewPostgresCOARepository(db),
		Vendor:      repository.NewPostgresVendorRepository(db),
		Customer:    repository.NewPostgresCustomerRepository(db),
		Item:        repository.NewPostgresItemRepository(db),
		Bank:        repository.NewPostgresBankRepository(db),
		TxManager:   repository.NewGormTxManager(db),
	}
}

func InitializeAuthUsecase(repos *Repositories, cfg config.Config) domain.AuthUsecase {
	tokenSvc := auth.NewJWTService(cfg.JwtSecret, cfg.JwtExpiry)
	cryptoSvc := helper.NewCryptoAdapter(cfg.AesKey)

	return authUsecase.NewAuthUsecase(
		repos.User,
		repos.Company,
		repos.CompanyUser,
		repos.Auth,
		tokenSvc,
		cryptoSvc,
		repos.TxManager,
		10*time.Second,
	)
}
