package app

import (
	"time"

	"BE-FINANCE/internal/domain"
	customerUsecase "BE-FINANCE/internal/usecase/customer"
)

func InitializeCustomerUsecase(repos *Repositories) domain.CustomerUsecase {
	return customerUsecase.NewCustomerUsecase(
		repos.Customer,
		10*time.Second,
	)
}
