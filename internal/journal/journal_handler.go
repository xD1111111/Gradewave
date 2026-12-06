package journal

import (
	"encoding/json/jsontext"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/xD1111111/Gradewave/internal/auth"
	"github.com/xD1111111/Gradewave/internal/store"
)

type StudentJournalQuery struct {
	OfferingsQuery
	CourseID *int64 `query:"course_id" json:"course_id" validate:"omitempty,gt=0" message:"must be positive"`
}

type TeacherJournalResponse struct {
	Enrollments []JournalEnrollmentResponse `json:"enrollments"`
	Assessments []AssessmentResponse        `json:"assessments"`
	Grades      []GradeResponse             `json:"grades"`
}

type JournalEnrollmentResponse struct {
	ID            int64  `json:"id"`
	StudentID     int64  `json:"student_id"`
	StudentNumber string `json:"student_number"`
	FullName      string `json:"full_name"`
}

type StudentJournalResponse struct {
	EnrollmentID    int64              `json:"enrollment_id"`
	OfferingID      int64              `json:"offering_id"`
	CourseID        int64              `json:"course_id"`
	CourseTitle     string             `json:"course_title"`
	AssessmentID    int64              `json:"assessment_id"`
	AssessmentTitle string             `json:"assessment_title"`
	MaxPoints       jsontext.Value     `json:"max_points"`
	Points          jsontext.Value     `json:"points"`
	Graded          bool               `json:"graded"`
	Feedback        []FeedbackResponse `json:"feedback"`
}

func (h *Handler) TeacherJournal(c fiber.Ctx) error {
	path := new(IDPath)
	if err := c.Bind().URI(path); err != nil {
		return err
	}
	result, err := h.repository.TeacherJournal(c.Context(), auth.Current(c).ID, path.ID)
	if err != nil {
		return journalError("reading teacher journal", err)
	}
	response := TeacherJournalResponse{
		Enrollments: make([]JournalEnrollmentResponse, len(result.Enrollments)),
		Assessments: make([]AssessmentResponse, len(result.Assessments)),
		Grades:      make([]GradeResponse, len(result.Grades)),
	}
	for i, row := range result.Enrollments {
		response.Enrollments[i] = JournalEnrollmentResponse(row)
	}
	for i, row := range result.Assessments {
		response.Assessments[i] = assessmentResponse(store.CreateAssessmentRow(row))
	}
	for i, row := range result.Grades {
		response.Grades[i] = gradeResponse(store.CreateGradeRow(row))
	}
	return c.JSON(response)
}

func (h *Handler) StudentJournal(c fiber.Ctx) error {
	request := new(StudentJournalQuery)
	if err := c.Bind().Query(request); err != nil {
		return err
	}
	params := store.StudentJournalParams{
		StudentID: auth.Current(c).ID, AcademicYear: request.AcademicYear, Term: request.Term,
		PageSize: request.PageSize, PageOffset: (request.Page - 1) * request.PageSize,
	}
	if request.CourseID != nil {
		params.CourseID = pgtype.Int8{Int64: *request.CourseID, Valid: true}
	}
	rows, err := h.repository.StudentJournal(c.Context(), params)
	if err != nil {
		return journalError("reading student journal", err)
	}
	response := make([]StudentJournalResponse, len(rows))
	for i, row := range rows {
		entry := StudentJournalResponse{
			EnrollmentID: row.EnrollmentID, OfferingID: row.OfferingID, CourseID: row.CourseID, CourseTitle: row.CourseTitle,
			AssessmentID: row.AssessmentID, AssessmentTitle: row.AssessmentTitle,
			MaxPoints: jsontext.Value(row.MaxPoints), Graded: row.Graded,
			Feedback: make([]FeedbackResponse, len(row.Feedback)),
		}
		if row.Graded {
			entry.Points = jsontext.Value(row.Points)
		}
		for j, comment := range row.Feedback {
			entry.Feedback[j] = feedbackResponse(comment)
		}
		response[i] = entry
	}
	return c.JSON(response)
}
