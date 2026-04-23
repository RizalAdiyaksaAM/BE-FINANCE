package routes

import (
	coaHandler "BE-FINANCE/internal/delivery/http/handler/coa"
	"BE-FINANCE/internal/delivery/http/middleware"
	"BE-FINANCE/internal/domain"

	"github.com/gofiber/fiber/v2"
)

func COARoutes(r fiber.Router, coaUC domain.COAUsecase, authUC domain.AuthUsecase, secret string) {
	h := coaHandler.NewCOAHandler(coaUC)
	authMw := middleware.NewAuthMiddleware(authUC, secret)

	coaGroup := r.Group("/coa")
	coaGroup.Use(authMw.Authenticate(), authMw.IsAdmin())
	{
		coaGroup.Get("/labels", h.GetLabels)
		coaGroup.Get("", h.GetList)
		coaGroup.Get("/:id", h.GetByID)
		coaGroup.Post("", h.Create)
		coaGroup.Patch("/:id", h.Update)
		coaGroup.Delete("/:id", h.Delete)
	}
}
