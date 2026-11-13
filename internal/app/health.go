package app

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
)

func (a *App) Health(c fiber.Ctx) error {
	if err := a.db.Ping(c.Context()); err != nil {
		return fiber.ErrServiceUnavailable
	}
	return c.Status(http.StatusOK).JSON(map[string]string{"status": "ok"})
}
