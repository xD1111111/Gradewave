package journal

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/xD1111111/Gradewave/internal/store"
)

func (r *SqlcRepository) CreateGrade(ctx context.Context, teacherID int64, input store.CreateGradeParams) (store.CreateGradeRow, error) {
	return r.assessmentTx(ctx, teacherID, input.AssessmentID, open, func(q *store.Queries) (store.CreateGradeRow, error) {
		if err := checkPoints(ctx, q, input.AssessmentID, input.EnrollmentID, input.Points); err != nil {
			return store.CreateGradeRow{}, err
		}
		return q.CreateGrade(ctx, input)
	})
}

func (r *SqlcRepository) UpdateGrade(ctx context.Context, teacherID int64, input store.UpdateGradeParams) (store.CreateGradeRow, error) {
	return r.assessmentTx(ctx, teacherID, input.AssessmentID, open, func(q *store.Queries) (store.CreateGradeRow, error) {
		if err := checkPoints(ctx, q, input.AssessmentID, input.EnrollmentID, input.Points); err != nil {
			return store.CreateGradeRow{}, err
		}
		row, err := q.UpdateGrade(ctx, input)
		if !errors.Is(err, pgx.ErrNoRows) {
			return store.CreateGradeRow(row), err
		}
		exists, err := q.GradeExists(ctx, store.GradeExistsParams{
			AssessmentID: input.AssessmentID, EnrollmentID: input.EnrollmentID,
		})
		if err != nil {
			return store.CreateGradeRow{}, err
		}
		if exists {
			return store.CreateGradeRow{}, ErrGradeVersion
		}
		return store.CreateGradeRow{}, ErrNotFound
	})
}

func (r *SqlcRepository) AddFeedback(ctx context.Context, teacherID int64, input store.AddFeedbackParams) (store.GradeFeedback, error) {
	return r.assessmentTx(ctx, teacherID, input.AssessmentID, open, func(q *store.Queries) (store.GradeFeedback, error) {
		row, err := q.AddFeedback(ctx, input)
		if errors.Is(err, pgx.ErrNoRows) {
			return store.GradeFeedback{}, ErrNotFound
		}
		return row, err
	})
}

func checkPoints(ctx context.Context, q *store.Queries, assessmentID, enrollmentID int64, points string) error {
	valid, err := q.PointsWithinMaximum(ctx, store.PointsWithinMaximumParams{
		AssessmentID: assessmentID, EnrollmentID: enrollmentID, Points: points,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if !valid {
		return ErrPointsMaximum
	}
	return nil
}
