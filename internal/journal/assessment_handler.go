package journal

import (
	"encoding/json/jsontext"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/xD1111111/Gradewave/internal/auth"
	"github.com/xD1111111/Gradewave/internal/store"
)

type ChangeMaxPointsRequest struct {
	MaxPoints jsontext.Value `json:"max_points" validate:"max_points" message:"must be greater than zero and at most 9999.99, with up to two decimal places"`
}

func (h *Handler) CreateAssessment(c fiber.Ctx) error {
	path := new(IDPath)
	if err := c.Bind().URI(path); err != nil {
		return err
	}
	request := new(AssessmentRequest)
	if err := c.Bind().JSON(request); err != nil {
		return err
	}
	assessment, err := h.repository.CreateAssessment(c.Context(), auth.Current(c).ID, store.CreateAssessmentParams{
		OfferingID: path.ID, Title: request.Title, MaxPoints: string(request.MaxPoints),
	})
	if err != nil {
		return journalError("creating assessment", err)
	}
	return c.Status(http.StatusCreated).JSON(assessmentResponse(assessment))
}

func (h *Handler) ChangeMaxPoints(c fiber.Ctx) error {
	path := new(IDPath)
	if err := c.Bind().URI(path); err != nil {
		return err
	}
	request := new(ChangeMaxPointsRequest)
	if err := c.Bind().JSON(request); err != nil {
		return err
	}
	assessment, err := h.repository.ChangeMaxPoints(c.Context(), auth.Current(c).ID, store.ChangeAssessmentMaxPointsParams{
		ID: path.ID, MaxPoints: string(request.MaxPoints),
	})
	if err != nil {
		return journalError("changing assessment maximum", err)
	}
	return c.JSON(assessmentResponse(assessment))
}

func (h *Handler) OpenAssessment(c fiber.Ctx) error {
	path := new(IDPath)
	if err := c.Bind().URI(path); err != nil {
		return err
	}
	assessment, err := h.repository.OpenAssessment(c.Context(), auth.Current(c).ID, path.ID)
	if err != nil {
		return journalError("opening assessment", err)
	}
	return c.JSON(assessmentResponse(assessment))
}

func (h *Handler) DeleteAssessment(c fiber.Ctx) error {
	path := new(IDPath)
	if err := c.Bind().URI(path); err != nil {
		return err
	}
	if err := h.repository.DeleteAssessment(c.Context(), auth.Current(c).ID, path.ID); err != nil {
		return journalError("deleting assessment", err)
	}
	return c.Status(http.StatusNoContent).Send(nil)
}

func assessmentResponse(row store.CreateAssessmentRow) AssessmentResponse {
	return AssessmentResponse{
		ID: row.ID, OfferingID: row.OfferingID, Title: row.Title,
		MaxPoints: jsontext.Value(row.MaxPoints), Status: row.Status,
	}
}
