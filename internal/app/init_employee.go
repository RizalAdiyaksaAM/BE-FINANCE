package app

import (
	"time"

	"BE-FINANCE/internal/domain"
	employeeUsecase "BE-FINANCE/internal/usecase/employee"
)

func InitializeEmployeeUsecase(repos *Repositories) domain.EmployeeUsecase {
	return employeeUsecase.NewEmployeeUsecase(
		repos.Employee,
		10*time.Second,
	)
}
