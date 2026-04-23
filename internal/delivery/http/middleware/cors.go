package middleware

import (
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

func CORSMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		origin := c.Get("Origin")

		allowedOrigins := map[string]bool{
			"http://localhost:5173":            true,
			"http://localhost:3000":            true,
			"http://localhost:3001":            true,
			"http://127.0.0.1:5173":            true,
			"https://ticketing.dev.jtisrv.com": true,
			"https://ticketing.stg.jtisrv.com": true,
		}

		allowed := allowedOrigins[origin]

		log.Printf("[CORS] Origin=%s allowed=%v method=%s path=%s", origin, allowed, c.Method(), c.Path())

		if allowed {
			c.Set("Access-Control-Allow-Origin", origin)
			c.Set("Access-Control-Allow-Credentials", "true")
			c.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-Requested-With")
			c.Set("Access-Control-Expose-Headers", "Content-Length, Content-Type, Authorization")
			c.Set("Access-Control-Max-Age", "86400")
		}

		if c.Method() == http.MethodOptions {
			log.Printf("[CORS] Preflight handled for %s", c.Path())
			return c.SendStatus(http.StatusNoContent)
		}

		return c.Next()
	}
}
