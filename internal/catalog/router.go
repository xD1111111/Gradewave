package catalog

import "github.com/gofiber/fiber/v3"

func RegisterRoutes(router fiber.Router, handler *Handler) {
	router.Get("/groups", handler.ListGroups)
	router.Post("/groups", handler.CreateGroup)
	router.Patch("/groups/:id", handler.UpdateGroup)

	router.Get("/students", handler.ListStudents)
	router.Post("/students", handler.CreateStudent)
	router.Patch("/students/:id", handler.UpdateStudent)

	router.Get("/teachers", handler.ListTeachers)
	router.Post("/teachers", handler.CreateTeacher)
	router.Patch("/teachers/:id", handler.UpdateTeacher)

	router.Get("/courses", handler.ListCourses)
	router.Post("/courses", handler.CreateCourse)
	router.Patch("/courses/:id", handler.UpdateCourse)
}
