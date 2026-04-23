package app

import (
	"time"

	"BE-FINANCE/internal/domain"
	"BE-FINANCE/internal/infrastructure/config"
	"BE-FINANCE/internal/infrastructure/helper"
	userUsecase "BE-FINANCE/internal/usecase/user"
)

func InitializeUserManagementUsecase(repos *Repositories, cfg config.Config) domain.UserManagementUsecase {
	cryptoSvc := helper.NewCryptoAdapter(cfg.AesKey)
	return userUsecase.NewUserManagementUsecase(
		repos.User,
		repos.Company,
		repos.CompanyUser,
		cryptoSvc,
		repos.TxManager,
		10*time.Second,
	)
}
