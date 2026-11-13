package app

import (
	"github.com/gofiber/fiber/v3"
	"github.com/xD1111111/Gradewave/internal/auth"
	"github.com/xD1111111/Gradewave/internal/catalog"
)

func registerRoutes(server *fiber.App, health fiber.Handler, handler *catalog.Handler, tokens auth.Tokens) {
	api := server.Group("/api")
	api.Get("/health", health)
	api.Use(tokens.Middleware())
	admin := api.Group("/admin", auth.Require(auth.Admin))
	catalog.RegisterRoutes(admin, handler)
}
