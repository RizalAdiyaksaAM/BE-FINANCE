package routes

import (
	authHandler "BE-FINANCE/internal/delivery/http/handler/auth"
	"BE-FINANCE/internal/delivery/http/middleware"
	"BE-FINANCE/internal/domain"

	"github.com/gofiber/fiber/v2"
)

func AuthRoutes(r fiber.Router, auc domain.AuthUsecase, secret string) {
	h := authHandler.NewAuthHandler(auc)
	authMw := middleware.NewAuthMiddleware(auc, secret)

	authGroup := r.Group("/auth")
	{
		authGroup.Post("/register", h.Register)
		authGroup.Post("/login", h.Login)
		authGroup.Post("/refresh-token", h.RefreshToken)

		protected := authGroup.Group("")
		protected.Use(authMw.Authenticate())
		{
			protected.Get("/profile", h.GetProfile)
			protected.Post("/logout", h.Logout)
		}
	}
}
