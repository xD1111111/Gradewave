package reports

import "github.com/gofiber/fiber/v3"

func RegisterRoutes(router fiber.Router, handler *Handler) {
	router.Get("/offering-averages", handler.OfferingAverages)
	router.Get("/pass-rates", handler.PassRates)
	router.Get("/grade-distribution", handler.GradeDistribution)
	router.Get("/missing-grades", handler.MissingGrades)
}
