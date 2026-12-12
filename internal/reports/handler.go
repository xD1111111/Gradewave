package reports

import (
	"encoding/json/jsontext"
	"fmt"
	"math/big"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/xD1111111/Gradewave/internal/auth"
	"github.com/xD1111111/Gradewave/internal/store"
)

type Handler struct {
	queries *store.Queries
}

func NewHandler(queries *store.Queries) *Handler {
	return new(Handler{queries: queries})
}

type ReportQuery struct {
	AcademicYear int16 `query:"academic_year" json:"academic_year" validate:"gte=2000,lte=9998" message:"must be between 2000 and 9998"`
	Term         int16 `query:"term" json:"term" validate:"oneof=1 2" message:"must be 1 or 2"`
}

type OfferingAveragesQuery struct {
	ReportQuery
	MinGrades int64 `query:"min_grades,default:1" json:"min_grades" validate:"gt=0" message:"must be positive"`
}

type PassRatesQuery struct {
	ReportQuery
	Threshold string `query:"threshold,default:60" json:"threshold" validate:"percent" message:"must be between 0 and 100, with up to two decimal places"`
}

type OfferingAverageResponse struct {
	OfferingID     int64          `json:"offering_id"`
	CourseTitle    string         `json:"course_title"`
	GroupCode      string         `json:"group_code"`
	GradeCount     int64          `json:"grade_count"`
	AveragePercent jsontext.Value `json:"average_percent"`
}

type PassRateResponse struct {
	GroupID        int64          `json:"group_id"`
	GroupCode      string         `json:"group_code"`
	GradeCount     int64          `json:"grade_count"`
	PassingCount   int64          `json:"passing_count"`
	PassingPercent jsontext.Value `json:"passing_percent"`
}

type GradeDistributionResponse struct {
	Range      string `json:"range"`
	GradeCount int64  `json:"grade_count"`
}

type MissingGradesResponse struct {
	StudentID    int64  `json:"student_id"`
	FullName     string `json:"full_name"`
	OfferingID   int64  `json:"offering_id"`
	CourseTitle  string `json:"course_title"`
	GroupCode    string `json:"group_code"`
	MissingCount int64  `json:"missing_count"`
}

func (h *Handler) OfferingAverages(c fiber.Ctx) error {
	request := new(OfferingAveragesQuery)
	if err := c.Bind().Query(request); err != nil {
		return err
	}
	rows, err := h.queries.OfferingGradeTotals(c.Context(), store.OfferingGradeTotalsParams{
		AcademicYear: request.AcademicYear, Term: request.Term, TeacherID: teacherScope(c), MinGrades: request.MinGrades,
	})
	if err != nil {
		return fmt.Errorf("reporting offering averages: %w", err)
	}
	response := []OfferingAverageResponse{}
	for len(rows) > 0 {
		offering := rows[0]
		var total big.Rat
		for len(rows) > 0 && rows[0].OfferingID == offering.OfferingID {
			row := rows[0]
			cents, ok := new(big.Int).SetString(row.TotalCents, 10)
			if !ok {
				return fmt.Errorf("invalid score total for offering %d", row.OfferingID)
			}
			total.Add(&total, new(big.Rat).SetFrac(cents, big.NewInt(row.MaxCents)))
			rows = rows[1:]
		}
		percent := total.Mul(&total, big.NewRat(100, offering.GradeCount))
		response = append(response, OfferingAverageResponse{
			OfferingID: offering.OfferingID, CourseTitle: offering.CourseTitle, GroupCode: offering.GroupCode,
			GradeCount: offering.GradeCount, AveragePercent: jsontext.Value(percent.FloatString(2)),
		})
	}
	return c.JSON(response)
}

func (h *Handler) PassRates(c fiber.Ctx) error {
	request := new(PassRatesQuery)
	if err := c.Bind().Query(request); err != nil {
		return err
	}
	rows, err := h.queries.PassRates(c.Context(), store.PassRatesParams{
		AcademicYear: request.AcademicYear, Term: request.Term, TeacherID: teacherScope(c), Threshold: request.Threshold,
	})
	if err != nil {
		return fmt.Errorf("reporting pass rates: %w", err)
	}
	response := make([]PassRateResponse, len(rows))
	for i, row := range rows {
		response[i] = PassRateResponse{
			GroupID: row.GroupID, GroupCode: row.GroupCode, GradeCount: row.GradeCount,
			PassingCount: row.PassingCount, PassingPercent: jsontext.Value(row.PassingPercent),
		}
	}
	return c.JSON(response)
}

func (h *Handler) GradeDistribution(c fiber.Ctx) error {
	request := new(ReportQuery)
	if err := c.Bind().Query(request); err != nil {
		return err
	}
	rows, err := h.queries.GradeDistribution(c.Context(), store.GradeDistributionParams{
		AcademicYear: request.AcademicYear, Term: request.Term, TeacherID: teacherScope(c),
	})
	if err != nil {
		return fmt.Errorf("reporting grade distribution: %w", err)
	}
	response := make([]GradeDistributionResponse, len(rows))
	for i, row := range rows {
		response[i] = GradeDistributionResponse(row)
	}
	return c.JSON(response)
}

func (h *Handler) MissingGrades(c fiber.Ctx) error {
	request := new(ReportQuery)
	if err := c.Bind().Query(request); err != nil {
		return err
	}
	rows, err := h.queries.MissingGrades(c.Context(), store.MissingGradesParams{
		AcademicYear: request.AcademicYear, Term: request.Term, TeacherID: teacherScope(c),
	})
	if err != nil {
		return fmt.Errorf("reporting missing grades: %w", err)
	}
	response := make([]MissingGradesResponse, len(rows))
	for i, row := range rows {
		response[i] = MissingGradesResponse(row)
	}
	return c.JSON(response)
}

func teacherScope(c fiber.Ctx) pgtype.Int8 {
	principal := auth.Current(c)
	return pgtype.Int8{Int64: principal.ID, Valid: principal.Role != auth.Admin}
}
