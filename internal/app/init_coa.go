package app

import (
	"time"

	"BE-FINANCE/internal/domain"
	coaUsecase "BE-FINANCE/internal/usecase/coa"
)

func InitializeCOAUsecase(repos *Repositories) domain.COAUsecase {
	return coaUsecase.NewCOAUsecase(
		repos.COA,
		10*time.Second,
	)
}
