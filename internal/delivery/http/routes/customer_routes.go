package routes

import (
	customerHandler "BE-FINANCE/internal/delivery/http/handler/customer"
	"BE-FINANCE/internal/delivery/http/middleware"
	"BE-FINANCE/internal/domain"

	"github.com/gofiber/fiber/v2"
)

func CustomerRoutes(r fiber.Router, customerUC domain.CustomerUsecase, authUC domain.AuthUsecase, secret string) {
	h := customerHandler.NewCustomerHandler(customerUC)
	authMw := middleware.NewAuthMiddleware(authUC, secret)

	customerGroup := r.Group("/customers")
	customerGroup.Use(authMw.Authenticate(), authMw.IsAdmin())
	{
		customerGroup.Get("", h.GetList)
		customerGroup.Get("/:id", h.GetByID)
		customerGroup.Post("", h.Create)
		customerGroup.Patch("/:id", h.Update)
		customerGroup.Delete("/:id", h.Delete)
	}
}
