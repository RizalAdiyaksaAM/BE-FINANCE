package routes

import (
	itemHandler "BE-FINANCE/internal/delivery/http/handler/item"
	"BE-FINANCE/internal/delivery/http/middleware"
	"BE-FINANCE/internal/domain"

	"github.com/gofiber/fiber/v2"
)

func ItemRoutes(r fiber.Router, itemUC domain.ItemUsecase, authUC domain.AuthUsecase, secret string) {
	h := itemHandler.NewItemHandler(itemUC)
	authMw := middleware.NewAuthMiddleware(authUC, secret)

	itemGroup := r.Group("/items")
	itemGroup.Use(authMw.Authenticate(), authMw.IsAdmin())
	{
		itemGroup.Get("", h.GetList)
		itemGroup.Get("/:id", h.GetByID)
		itemGroup.Post("", h.Create)
		itemGroup.Patch("/:id", h.Update)
		itemGroup.Delete("/:id", h.Delete)
	}
}
