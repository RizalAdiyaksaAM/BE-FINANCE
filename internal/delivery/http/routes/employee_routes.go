package routes

import (
	employeeHandler "BE-FINANCE/internal/delivery/http/handler/employee"
	"BE-FINANCE/internal/delivery/http/middleware"
	"BE-FINANCE/internal/domain"

	"github.com/gofiber/fiber/v2"
)

func EmployeeRoutes(r fiber.Router, employeeUC domain.EmployeeUsecase, authUC domain.AuthUsecase, secret string) {
	h := employeeHandler.NewEmployeeHandler(employeeUC)
	authMw := middleware.NewAuthMiddleware(authUC, secret)

	empGroup := r.Group("/employees")
	empGroup.Use(authMw.Authenticate(), authMw.IsAdmin())
	{
		empGroup.Get("", h.GetList)
		empGroup.Get("/:id", h.GetByID)
		empGroup.Post("", h.Create)
		empGroup.Patch("/:id", h.Update)
		empGroup.Delete("/:id", h.Delete)
	}
}
