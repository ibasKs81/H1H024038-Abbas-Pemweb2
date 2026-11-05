package middleware

import (
	"os"

	"github.com/gofiber/fiber/v3"
)

// KunciApi memeriksa keberadaan dan kecocokan header X-Api-Key dengan nilai di .env
func KunciApi(kunciDiharapkan ...string) fiber.Handler {
	var targetKey string
	if len(kunciDiharapkan) > 0 && kunciDiharapkan[0] != "" {
		targetKey = kunciDiharapkan[0]
	} else {
		targetKey = os.Getenv("API_KEY")
		if targetKey == "" {
			targetKey = "secret123"
		}
	}

	return func(c fiber.Ctx) error {
		kunciRequest := c.Get("X-Api-Key")
		if kunciRequest == "" || kunciRequest != targetKey {
			return fiber.NewError(fiber.StatusUnauthorized, "Akses ditolak: API Key tidak valid atau tidak disertakan")
		}
		return c.Next()
	}
}
