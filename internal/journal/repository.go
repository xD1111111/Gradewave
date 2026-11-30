package journal

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xD1111111/Gradewave/internal/store"
)

var (
	ErrOfferingNotFound  = errors.New("offering not found")
	ErrDuplicate         = errors.New("record already exists")
	ErrReferenceNotFound = errors.New("referenced record does not exist")
	ErrStudentGroup      = errors.New("all students must belong to the offering's group")
	ErrNotFound          = errors.New("record not found")
	ErrAssessmentState   = errors.New("invalid assessment state")
	ErrAssessmentGraded  = errors.New("assessment has grades")
	ErrPointsMaximum     = errors.New("points exceed the assessment maximum")
	ErrGradeVersion      = errors.New("grade version is stale")
)

type SqlcRepository struct {
	db *pgxpool.Pool
	q  *store.Queries
}

type CreatedOffering struct {
	Offering    store.CourseOffering
	Enrollments []store.Enrollment
	Assessments []store.CreateAssessmentRow
}

func NewSqlcRepository(db *pgxpool.Pool) *SqlcRepository {
	return new(SqlcRepository{db: db, q: store.New(db)})
}

func (r *SqlcRepository) CreateOffering(ctx context.Context, input store.CreateOfferingParams, studentIDs []int64, assessments []store.CreateAssessmentParams) (CreatedOffering, error) {
	var result CreatedOffering
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if err := checkStudents(ctx, q, input.GroupID, studentIDs); err != nil {
			return err
		}
		offering, err := q.CreateOffering(ctx, input)
		if err != nil {
			return err
		}
		result.Offering = offering
		result.Enrollments = make([]store.Enrollment, 0, len(studentIDs))
		for _, id := range studentIDs {
			enrollment, err := q.CreateEnrollment(ctx, store.CreateEnrollmentParams{OfferingID: offering.ID, StudentID: id})
			if err != nil {
				return err
			}
			result.Enrollments = append(result.Enrollments, enrollment)
		}
		result.Assessments = make([]store.CreateAssessmentRow, 0, len(assessments))
		for _, params := range assessments {
			params.OfferingID = offering.ID
			assessment, err := q.CreateAssessment(ctx, params)
			if err != nil {
				return err
			}
			result.Assessments = append(result.Assessments, assessment)
		}
		return nil
	})
	return result, writeError(err)
}

func (r *SqlcRepository) EnrollStudent(ctx context.Context, input store.CreateEnrollmentParams) (store.Enrollment, error) {
	var enrollment store.Enrollment
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		groupID, err := q.OfferingGroup(ctx, input.OfferingID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrOfferingNotFound
		}
		if err != nil {
			return err
		}
		if err := checkStudents(ctx, q, groupID, []int64{input.StudentID}); err != nil {
			return err
		}
		enrollment, err = q.CreateEnrollment(ctx, input)
		return err
	})
	return enrollment, writeError(err)
}

func (r *SqlcRepository) TeacherOfferings(ctx context.Context, input store.TeacherOfferingsParams) ([]store.TeacherOfferingsRow, error) {
	return r.q.TeacherOfferings(ctx, input)
}

func (r *SqlcRepository) StudentOfferings(ctx context.Context, input store.StudentOfferingsParams) ([]store.StudentOfferingsRow, error) {
	return r.q.StudentOfferings(ctx, input)
}

func checkStudents(ctx context.Context, q *store.Queries, groupID int64, ids []int64) error {
	students, err := q.LockStudents(ctx, ids)
	if err != nil {
		return err
	}
	if len(students) != len(ids) {
		return ErrReferenceNotFound
	}
	for _, student := range students {
		if student.GroupID != groupID {
			return ErrStudentGroup
		}
	}
	return nil
}

func writeError(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.Code {
		case "23505":
			return ErrDuplicate
		case "23503":
			return ErrReferenceNotFound
		}
	}
	return err
}
