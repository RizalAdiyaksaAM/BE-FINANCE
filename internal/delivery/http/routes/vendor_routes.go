package routes

import (
	vendorHandler "BE-FINANCE/internal/delivery/http/handler/vendor"
	"BE-FINANCE/internal/delivery/http/middleware"
	"BE-FINANCE/internal/domain"

	"github.com/gofiber/fiber/v2"
)

func VendorRoutes(r fiber.Router, vendorUC domain.VendorUsecase, authUC domain.AuthUsecase, secret string) {
	h := vendorHandler.NewVendorHandler(vendorUC)
	authMw := middleware.NewAuthMiddleware(authUC, secret)

	vendorGroup := r.Group("/vendors")
	vendorGroup.Use(authMw.Authenticate(), authMw.IsAdmin())
	{
		vendorGroup.Get("", h.GetList)
		vendorGroup.Get("/:id", h.GetByID)
		vendorGroup.Post("", h.Create)
		vendorGroup.Patch("/:id", h.Update)
		vendorGroup.Delete("/:id", h.Delete)
	}
}
