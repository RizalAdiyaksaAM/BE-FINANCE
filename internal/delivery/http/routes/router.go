package routes

import (
	"BE-FINANCE/internal/domain"

	"github.com/gofiber/fiber/v2"
)

func RegisterWebsRoutes(
	r *fiber.App,
	authUC domain.AuthUsecase,
	userUC domain.UserManagementUsecase,
	employeeUC domain.EmployeeUsecase,
	coaUC domain.COAUsecase,
	vendorUC domain.VendorUsecase,
	customerUC domain.CustomerUsecase,
	itemUC domain.ItemUsecase,
	bankUC domain.BankUsecase,
	jwtSecret string,
) {
	v1 := r.Group("/api/v1")

	AuthRoutes(v1, authUC, jwtSecret)
	UserRoutes(v1, userUC, authUC, jwtSecret)
	EmployeeRoutes(v1, employeeUC, authUC, jwtSecret)
	COARoutes(v1, coaUC, authUC, jwtSecret)
	VendorRoutes(v1, vendorUC, authUC, jwtSecret)
	CustomerRoutes(v1, customerUC, authUC, jwtSecret)
	ItemRoutes(v1, itemUC, authUC, jwtSecret)
	BankRoutes(v1, bankUC, authUC, jwtSecret)
}
