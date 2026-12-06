package journal

import "github.com/gofiber/fiber/v3"

func RegisterAdminRoutes(router fiber.Router, handler *Handler) {
	router.Post("/offerings", handler.CreateOffering)
	router.Post("/offerings/:id/enrollments", handler.EnrollStudent)
}

func RegisterTeacherRoutes(router fiber.Router, handler *Handler) {
	router.Get("/offerings", handler.TeacherOfferings)
	router.Get("/offerings/:id/journal", handler.TeacherJournal)
	router.Post("/offerings/:id/assessments", handler.CreateAssessment)
	router.Patch("/assessments/:id", handler.ChangeMaxPoints)
	router.Post("/assessments/:id/open", handler.OpenAssessment)
	router.Delete("/assessments/:id", handler.DeleteAssessment)
	router.Post("/assessments/:id/grades/:enrollment_id", handler.CreateGrade)
	router.Patch("/assessments/:id/grades/:enrollment_id", handler.UpdateGrade)
	router.Post("/assessments/:id/grades/:enrollment_id/feedback", handler.AddFeedback)
}

func RegisterStudentRoutes(router fiber.Router, handler *Handler) {
	router.Get("/offerings", handler.StudentOfferings)
	router.Get("/journal", handler.StudentJournal)
}
