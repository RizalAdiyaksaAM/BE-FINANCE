package app

import (
	"time"

	"BE-FINANCE/internal/domain"
	bankUsecase "BE-FINANCE/internal/usecase/bank"
)

func InitializeBankUsecase(repos *Repositories) domain.BankUsecase {
	return bankUsecase.NewBankUsecase(
		repos.Bank,
		10*time.Second,
	)
}
