package routes

import (
	bankHandler "BE-FINANCE/internal/delivery/http/handler/bank"
	"BE-FINANCE/internal/delivery/http/middleware"
	"BE-FINANCE/internal/domain"

	"github.com/gofiber/fiber/v2"
)

func BankRoutes(r fiber.Router, bankUC domain.BankUsecase, authUC domain.AuthUsecase, secret string) {
	h := bankHandler.NewBankHandler(bankUC)
	authMw := middleware.NewAuthMiddleware(authUC, secret)

	bankGroup := r.Group("/banks")
	bankGroup.Use(authMw.Authenticate(), authMw.IsAdmin())
	{
		bankGroup.Get("", h.GetList)
		bankGroup.Get("/:id", h.GetByID)
		bankGroup.Post("", h.Create)
		bankGroup.Patch("/:id", h.Update)
		bankGroup.Post("/:id/approve", h.Approve)
		bankGroup.Post("/:id/reject", h.Reject)
		bankGroup.Patch("/:id/status", h.SetActive)
		bankGroup.Delete("/:id", h.Delete)
	}
}
