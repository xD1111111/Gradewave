package journal

import (
	"encoding/json/jsontext"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/xD1111111/Gradewave/internal/auth"
	"github.com/xD1111111/Gradewave/internal/store"
)

type GradePath struct {
	IDPath
	EnrollmentID int64 `uri:"enrollment_id" json:"enrollment_id" validate:"gt=0" message:"must be positive"`
}

type CreateGradeRequest struct {
	Points jsontext.Value `json:"points" validate:"points" message:"must be between 0 and 9999.99, with up to two decimal places"`
}

type UpdateGradeRequest struct {
	CreateGradeRequest
	Version int32 `json:"version" validate:"gt=0" message:"must be positive"`
}

type GradeResponse struct {
	AssessmentID int64          `json:"assessment_id"`
	EnrollmentID int64          `json:"enrollment_id"`
	Points       jsontext.Value `json:"points"`
	Version      int32          `json:"version"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

func (h *Handler) CreateGrade(c fiber.Ctx) error {
	path := new(GradePath)
	if err := c.Bind().URI(path); err != nil {
		return err
	}
	request := new(CreateGradeRequest)
	if err := c.Bind().JSON(request); err != nil {
		return err
	}
	grade, err := h.repository.CreateGrade(c.Context(), auth.Current(c).ID, store.CreateGradeParams{
		AssessmentID: path.ID, EnrollmentID: path.EnrollmentID, Points: string(request.Points),
	})
	if err != nil {
		return journalError("creating grade", err)
	}
	return c.Status(http.StatusCreated).JSON(gradeResponse(grade))
}

func (h *Handler) UpdateGrade(c fiber.Ctx) error {
	path := new(GradePath)
	if err := c.Bind().URI(path); err != nil {
		return err
	}
	request := new(UpdateGradeRequest)
	if err := c.Bind().JSON(request); err != nil {
		return err
	}
	grade, err := h.repository.UpdateGrade(c.Context(), auth.Current(c).ID, store.UpdateGradeParams{
		AssessmentID: path.ID, EnrollmentID: path.EnrollmentID, Points: string(request.Points), Version: request.Version,
	})
	if err != nil {
		return journalError("updating grade", err)
	}
	return c.JSON(gradeResponse(grade))
}

func gradeResponse(row store.CreateGradeRow) GradeResponse {
	return GradeResponse{
		AssessmentID: row.AssessmentID, EnrollmentID: row.EnrollmentID,
		Points: jsontext.Value(row.Points), Version: row.Version, UpdatedAt: row.UpdatedAt.Time,
	}
}
