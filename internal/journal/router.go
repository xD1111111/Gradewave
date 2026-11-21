package journal

import "github.com/gofiber/fiber/v3"

func RegisterAdminRoutes(router fiber.Router, handler *Handler) {
	router.Post("/offerings", handler.CreateOffering)
	router.Post("/offerings/:id/enrollments", handler.EnrollStudent)
}

func RegisterTeacherRoutes(router fiber.Router, handler *Handler) {
	router.Get("/offerings", handler.TeacherOfferings)
}

func RegisterStudentRoutes(router fiber.Router, handler *Handler) {
	router.Get("/offerings", handler.StudentOfferings)
}
