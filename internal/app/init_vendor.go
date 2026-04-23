package app

import (
	"time"

	"BE-FINANCE/internal/domain"
	vendorUsecase "BE-FINANCE/internal/usecase/vendor"
)

func InitializeVendorUsecase(repos *Repositories) domain.VendorUsecase {
	return vendorUsecase.NewVendorUsecase(
		repos.Vendor,
		10*time.Second,
	)
}
