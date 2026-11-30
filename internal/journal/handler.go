package journal

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/xD1111111/Gradewave/internal/auth"
	"github.com/xD1111111/Gradewave/internal/middleware"
	"github.com/xD1111111/Gradewave/internal/store"
)

type Handler struct {
	repository *SqlcRepository
}

func NewHandler(repository *SqlcRepository) *Handler {
	return new(Handler{repository: repository})
}

type CreateOfferingRequest struct {
	CourseID     int64               `json:"course_id" validate:"gt=0" message:"must be positive"`
	GroupID      int64               `json:"group_id" validate:"gt=0" message:"must be positive"`
	TeacherID    int64               `json:"teacher_id" validate:"gt=0" message:"must be positive"`
	AcademicYear int16               `json:"academic_year" validate:"gte=2000,lte=9998" message:"must be between 2000 and 9998"`
	Term         int16               `json:"term" validate:"oneof=1 2" message:"must be 1 or 2"`
	StudentIDs   []int64             `json:"student_ids" validate:"min=1,unique,dive,gt=0" message:"must contain unique positive student IDs"`
	Assessments  []AssessmentRequest `json:"assessments" mod:"dive" validate:"min=1,unique=Title,dive" message:"must contain at least one assessment, and titles must be unique"`
}

type AssessmentRequest struct {
	Title     string         `json:"title" mod:"trim" validate:"plain_text"`
	MaxPoints jsontext.Value `json:"max_points" validate:"max_points"`
}

type IDPath struct {
	ID int64 `uri:"id" json:"id" validate:"gt=0" message:"must be positive"`
}

type EnrollStudentRequest struct {
	StudentID int64 `json:"student_id" validate:"gt=0" message:"must be positive"`
}

type OfferingsQuery struct {
	AcademicYear int16 `query:"academic_year" json:"academic_year" validate:"gte=2000,lte=9998" message:"must be between 2000 and 9998"`
	Term         int16 `query:"term" json:"term" validate:"oneof=1 2" message:"must be 1 or 2"`
	Page         int32 `query:"page,default:1" json:"page" validate:"gte=1,lte=10000000" message:"must be between 1 and 10000000"`
	PageSize     int32 `query:"page_size,default:20" json:"page_size" validate:"gte=1,lte=100" message:"must be between 1 and 100"`
}

type TeacherOfferingsQuery struct {
	OfferingsQuery
	GroupID *int64 `query:"group_id" json:"group_id" validate:"omitempty,gt=0" message:"must be positive"`
}

type CreateOfferingResponse struct {
	Offering    OfferingResponse     `json:"offering"`
	Enrollments []EnrollmentResponse `json:"enrollments"`
	Assessments []AssessmentResponse `json:"assessments"`
}

type OfferingResponse struct {
	ID           int64 `json:"id"`
	CourseID     int64 `json:"course_id"`
	GroupID      int64 `json:"group_id"`
	TeacherID    int64 `json:"teacher_id"`
	AcademicYear int16 `json:"academic_year"`
	Term         int16 `json:"term"`
}

type EnrollmentResponse struct {
	ID         int64     `json:"id"`
	OfferingID int64     `json:"offering_id"`
	StudentID  int64     `json:"student_id"`
	EnrolledAt time.Time `json:"enrolled_at"`
}

type AssessmentResponse struct {
	ID         int64          `json:"id"`
	OfferingID int64          `json:"offering_id"`
	Title      string         `json:"title"`
	MaxPoints  jsontext.Value `json:"max_points"`
	Status     string         `json:"status"`
}

type StudentOfferingResponse struct {
	ID           int64  `json:"id"`
	AcademicYear int16  `json:"academic_year"`
	Term         int16  `json:"term"`
	CourseID     int64  `json:"course_id"`
	CourseTitle  string `json:"course_title"`
}

type TeacherOfferingResponse struct {
	ID           int64  `json:"id"`
	AcademicYear int16  `json:"academic_year"`
	Term         int16  `json:"term"`
	CourseID     int64  `json:"course_id"`
	CourseTitle  string `json:"course_title"`
	GroupID      int64  `json:"group_id"`
	GroupCode    string `json:"group_code"`
}

func (h *Handler) CreateOffering(c fiber.Ctx) error {
	request := new(CreateOfferingRequest)
	if err := c.Bind().JSON(request); err != nil {
		return err
	}
	assessments := make([]store.CreateAssessmentParams, len(request.Assessments))
	for i, assessment := range request.Assessments {
		assessments[i] = store.CreateAssessmentParams{Title: assessment.Title, MaxPoints: string(assessment.MaxPoints)}
	}
	result, err := h.repository.CreateOffering(c.Context(), store.CreateOfferingParams{
		CourseID: request.CourseID, GroupID: request.GroupID, TeacherID: request.TeacherID,
		AcademicYear: request.AcademicYear, Term: request.Term,
	}, request.StudentIDs, assessments)
	if err != nil {
		return journalError("creating offering", err)
	}
	response := CreateOfferingResponse{
		Offering:    OfferingResponse(result.Offering),
		Enrollments: make([]EnrollmentResponse, len(result.Enrollments)),
		Assessments: make([]AssessmentResponse, len(result.Assessments)),
	}
	for i, enrollment := range result.Enrollments {
		response.Enrollments[i] = enrollmentResponse(enrollment)
	}
	for i, assessment := range result.Assessments {
		response.Assessments[i] = assessmentResponse(assessment)
	}
	return c.Status(http.StatusCreated).JSON(response)
}

func (h *Handler) EnrollStudent(c fiber.Ctx) error {
	path := new(IDPath)
	if err := c.Bind().URI(path); err != nil {
		return err
	}
	request := new(EnrollStudentRequest)
	if err := c.Bind().JSON(request); err != nil {
		return err
	}
	enrollment, err := h.repository.EnrollStudent(c.Context(), store.CreateEnrollmentParams{
		OfferingID: path.ID, StudentID: request.StudentID,
	})
	if err != nil {
		return journalError("enrolling student", err)
	}
	return c.Status(http.StatusCreated).JSON(enrollmentResponse(enrollment))
}

func (h *Handler) TeacherOfferings(c fiber.Ctx) error {
	request := new(TeacherOfferingsQuery)
	if err := c.Bind().Query(request); err != nil {
		return err
	}
	params := store.TeacherOfferingsParams{
		TeacherID: auth.Current(c).ID, AcademicYear: request.AcademicYear, Term: request.Term,
		PageSize: request.PageSize, PageOffset: (request.Page - 1) * request.PageSize,
	}
	if request.GroupID != nil {
		params.GroupID = pgtype.Int8{Int64: *request.GroupID, Valid: true}
	}
	rows, err := h.repository.TeacherOfferings(c.Context(), params)
	if err != nil {
		return fmt.Errorf("listing teacher offerings: %w", err)
	}
	response := make([]TeacherOfferingResponse, len(rows))
	for i, row := range rows {
		response[i] = TeacherOfferingResponse(row)
	}
	return c.JSON(response)
}

func (h *Handler) StudentOfferings(c fiber.Ctx) error {
	request := new(OfferingsQuery)
	if err := c.Bind().Query(request); err != nil {
		return err
	}
	rows, err := h.repository.StudentOfferings(c.Context(), store.StudentOfferingsParams{
		StudentID: auth.Current(c).ID, AcademicYear: request.AcademicYear, Term: request.Term,
		PageSize: request.PageSize, PageOffset: (request.Page - 1) * request.PageSize,
	})
	if err != nil {
		return fmt.Errorf("listing student offerings: %w", err)
	}
	response := make([]StudentOfferingResponse, len(rows))
	for i, row := range rows {
		response[i] = StudentOfferingResponse(row)
	}
	return c.JSON(response)
}

func enrollmentResponse(enrollment store.Enrollment) EnrollmentResponse {
	return EnrollmentResponse{
		ID: enrollment.ID, OfferingID: enrollment.OfferingID,
		StudentID: enrollment.StudentID, EnrolledAt: enrollment.EnrolledAt.Time,
	}
}

func journalError(operation string, err error) error {
	switch {
	case errors.Is(err, ErrOfferingNotFound), errors.Is(err, ErrNotFound):
		return new(middleware.AppError{StatusCode: http.StatusNotFound, Code: "not_found", Message: err.Error()})
	case errors.Is(err, ErrDuplicate):
		return new(middleware.AppError{StatusCode: http.StatusConflict, Code: "duplicate_record", Message: err.Error()})
	case errors.Is(err, ErrReferenceNotFound):
		return new(middleware.AppError{StatusCode: http.StatusBadRequest, Code: "reference_not_found", Message: err.Error()})
	case errors.Is(err, ErrStudentGroup):
		return new(middleware.AppError{StatusCode: http.StatusBadRequest, Code: "student_group_mismatch", Message: err.Error()})
	case errors.Is(err, ErrAssessmentState):
		return new(middleware.AppError{StatusCode: http.StatusConflict, Code: "assessment_state_conflict", Message: err.Error()})
	case errors.Is(err, ErrAssessmentGraded):
		return new(middleware.AppError{StatusCode: http.StatusConflict, Code: "assessment_has_grades", Message: err.Error()})
	case errors.Is(err, ErrGradeVersion):
		return new(middleware.AppError{StatusCode: http.StatusConflict, Code: "grade_version_conflict", Message: err.Error()})
	case errors.Is(err, ErrPointsMaximum):
		return new(middleware.AppError{StatusCode: http.StatusBadRequest, Code: "points_exceed_maximum", Message: err.Error()})
	default:
		return fmt.Errorf("%s: %w", operation, err)
	}
}
