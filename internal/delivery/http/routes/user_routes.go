package routes

import (
	userHandler "BE-FINANCE/internal/delivery/http/handler/user"
	"BE-FINANCE/internal/delivery/http/middleware"
	"BE-FINANCE/internal/domain"

	"github.com/gofiber/fiber/v2"
)

func UserRoutes(r fiber.Router, userUC domain.UserManagementUsecase, authUC domain.AuthUsecase, secret string) {
	h := userHandler.NewUserHandler(userUC)
	authMw := middleware.NewAuthMiddleware(authUC, secret)

	userGroup := r.Group("/users")
	userGroup.Use(authMw.Authenticate(), authMw.IsAdmin())
	{
		userGroup.Get("", h.GetListUser)
		userGroup.Get("/:id", h.GetByID)
		userGroup.Post("", h.CreateUser)
		userGroup.Patch("/:id", h.UpdateUser)
		userGroup.Delete("/:id", h.DeleteUser)
	}
}
