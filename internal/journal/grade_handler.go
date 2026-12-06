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

type AddFeedbackRequest struct {
	Body string `json:"body" mod:"trim" validate:"plain_text" message:"must contain non-blank text without NUL characters"`
}

type FeedbackResponse struct {
	ID           int64      `json:"id"`
	EnrollmentID int64      `json:"enrollment_id"`
	AssessmentID int64      `json:"assessment_id"`
	Body         string     `json:"body"`
	CreatedAt    *time.Time `json:"created_at"`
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

func (h *Handler) AddFeedback(c fiber.Ctx) error {
	path := new(GradePath)
	if err := c.Bind().URI(path); err != nil {
		return err
	}
	request := new(AddFeedbackRequest)
	if err := c.Bind().JSON(request); err != nil {
		return err
	}
	feedback, err := h.repository.AddFeedback(c.Context(), auth.Current(c).ID, store.AddFeedbackParams{
		AssessmentID: path.ID, EnrollmentID: path.EnrollmentID, Body: request.Body,
	})
	if err != nil {
		return journalError("adding grade feedback", err)
	}
	return c.Status(http.StatusCreated).JSON(feedbackResponse(feedback))
}

func gradeResponse(row store.CreateGradeRow) GradeResponse {
	return GradeResponse{
		AssessmentID: row.AssessmentID, EnrollmentID: row.EnrollmentID,
		Points: jsontext.Value(row.Points), Version: row.Version, UpdatedAt: row.UpdatedAt.Time,
	}
}

func feedbackResponse(row store.GradeFeedback) FeedbackResponse {
	response := FeedbackResponse{
		ID: row.ID, EnrollmentID: row.EnrollmentID, AssessmentID: row.AssessmentID, Body: row.Body,
	}
	if row.CreatedAt.Valid {
		response.CreatedAt = new(row.CreatedAt.Time)
	}
	return response
}
