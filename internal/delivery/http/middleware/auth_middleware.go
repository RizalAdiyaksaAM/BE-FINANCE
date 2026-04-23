package middleware

import (
	"net/http"
	"strings"

	"BE-FINANCE/internal/delivery/http/responses"
	"BE-FINANCE/internal/domain"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type AuthMiddleware struct {
	authUC domain.AuthUsecase
	secret string
}

func NewAuthMiddleware(auc domain.AuthUsecase, secret string) *AuthMiddleware {
	return &AuthMiddleware{
		authUC: auc,
		secret: secret,
	}
}

func (m *AuthMiddleware) Authenticate() fiber.Handler {
	return func(c *fiber.Ctx) error {
		tokenString := m.extractToken(c.Get("Authorization"))
		if tokenString == "" {
			return responses.ErrorResponse(c, http.StatusUnauthorized, "Akses ditolak", "Token tidak ditemukan di header")
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, domain.ErrUnauthorized
			}
			return []byte(m.secret), nil
		})

		if err != nil || !token.Valid {
			return responses.ErrorResponse(c, http.StatusUnauthorized, "Akses ditolak", "Token tidak valid atau sudah kedaluwarsa")
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return responses.ErrorResponse(c, http.StatusUnauthorized, "Akses ditolak", "Gagal membaca data token")
		}

		authUUID, ok := claims["auth_uuid"].(string)
		if !ok || authUUID == "" {
			return responses.ErrorResponse(c, http.StatusUnauthorized, "Akses ditolak", "Token tidak valid")
		}

		userIDStr, ok := claims["user_id"].(string)
		if !ok || userIDStr == "" {
			return responses.ErrorResponse(c, http.StatusUnauthorized, "Akses ditolak", "Token tidak valid")
		}

		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			return responses.ErrorResponse(c, http.StatusUnauthorized, "Akses ditolak", "Token tidak valid")
		}

		if err := m.authUC.ValidateSession(c.UserContext(), authUUID, userID); err != nil {
			return responses.ErrorResponse(c, http.StatusUnauthorized, "Akses ditolak", "Token tidak valid atau sudah logout")
		}

		c.Locals("user_id", userIDStr)
		c.Locals("role", claims["role"])
		if companyID, ok := claims["company_id"].(string); ok {
			c.Locals("company_id", companyID)
		}
		c.Locals("auth_uuid", authUUID)

		return c.Next()
	}
}

func (m *AuthMiddleware) RoleRestriction(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRole, ok := c.Locals("role").(string)
		if !ok || userRole == "" {
			return responses.ErrorResponse(c, http.StatusUnauthorized, "Akses ditolak", "Role tidak ditemukan")
		}

		authorized := false
		for _, role := range roles {
			if strings.EqualFold(role, userRole) {
				authorized = true
				break
			}
		}

		if !authorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Akses ditolak", "Anda tidak memiliki izin untuk akses ini")
		}

		return c.Next()
	}
}

func (m *AuthMiddleware) extractToken(authHeader string) string {
	t := strings.Split(authHeader, " ")
	if len(t) == 2 && strings.EqualFold(t[0], "Bearer") {
		return t[1]
	}
	return ""
}

func (m *AuthMiddleware) IsAdmin() fiber.Handler {
	return func(c *fiber.Ctx) error {
		role, ok := c.Locals("role").(string)
		if !ok || role != domain.RoleAdmin {
			return responses.ErrorResponse(c, http.StatusForbidden, "Akses ditolak", "Akses ditolak: Anda bukan Admin")
		}
		return c.Next()
	}
}

func (m *AuthMiddleware) IsUser() fiber.Handler {
	return func(c *fiber.Ctx) error {
		role, ok := c.Locals("role").(string)
		if !ok || (role != domain.RoleUser && role != domain.RoleAdmin) {
			return responses.ErrorResponse(c, http.StatusForbidden, "Akses ditolak", "Akses ditolak: Silakan login sebagai User")
		}
		return c.Next()
	}
}
