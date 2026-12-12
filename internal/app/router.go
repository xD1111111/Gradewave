package app

import (
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xD1111111/Gradewave/internal/auth"
	"github.com/xD1111111/Gradewave/internal/catalog"
	"github.com/xD1111111/Gradewave/internal/journal"
	"github.com/xD1111111/Gradewave/internal/reports"
	"github.com/xD1111111/Gradewave/internal/store"
)

func registerRoutes(server *fiber.App, health fiber.Handler, db *pgxpool.Pool, tokens auth.Tokens) {
	api := server.Group("/api")
	api.Get("/health", health)
	api.Use(tokens.Middleware())
	admin := api.Group("/admin", auth.Require(auth.Admin))
	catalog.RegisterRoutes(admin, catalog.NewHandler(catalog.NewSqlcRepository(db)))
	handler := journal.NewHandler(journal.NewSqlcRepository(db))
	journal.RegisterAdminRoutes(admin, handler)
	journal.RegisterTeacherRoutes(api.Group("/teacher", auth.Require(auth.Teacher)), handler)
	journal.RegisterStudentRoutes(api.Group("/student", auth.Require(auth.Student)), handler)
	reports.RegisterRoutes(api.Group("/reports", auth.Require(auth.Admin, auth.Teacher)), reports.NewHandler(store.New(db)))
}
