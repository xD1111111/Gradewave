package journal

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/xD1111111/Gradewave/internal/store"
)

const (
	draft = "draft"
	open  = "open"
)

func (r *SqlcRepository) CreateAssessment(ctx context.Context, teacherID int64, input store.CreateAssessmentParams) (store.CreateAssessmentRow, error) {
	owns, err := r.q.TeacherOwnsOffering(ctx, store.TeacherOwnsOfferingParams{ID: input.OfferingID, TeacherID: teacherID})
	if err != nil {
		return store.CreateAssessmentRow{}, err
	}
	if !owns {
		return store.CreateAssessmentRow{}, ErrOfferingNotFound
	}
	row, err := r.q.CreateAssessment(ctx, input)
	return row, writeError(err)
}

func (r *SqlcRepository) ChangeMaxPoints(ctx context.Context, teacherID int64, input store.ChangeAssessmentMaxPointsParams) (store.CreateAssessmentRow, error) {
	return r.assessmentTx(ctx, teacherID, input.ID, draft, func(q *store.Queries) (store.CreateAssessmentRow, error) {
		row, err := q.ChangeAssessmentMaxPoints(ctx, input)
		return store.CreateAssessmentRow(row), err
	})
}

func (r *SqlcRepository) OpenAssessment(ctx context.Context, teacherID, id int64) (store.CreateAssessmentRow, error) {
	return r.assessmentTx(ctx, teacherID, id, draft, func(q *store.Queries) (store.CreateAssessmentRow, error) {
		row, err := q.OpenAssessment(ctx, id)
		return store.CreateAssessmentRow(row), err
	})
}

func (r *SqlcRepository) DeleteAssessment(ctx context.Context, teacherID, id int64) error {
	_, err := r.assessmentTx(ctx, teacherID, id, draft, func(q *store.Queries) (struct{}, error) {
		err := q.DeleteAssessment(ctx, id)
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && (pgErr.Code == "23503" || pgErr.Code == "23001") {
			return struct{}{}, ErrAssessmentGraded
		}
		return struct{}{}, err
	})
	return err
}

func (r *SqlcRepository) assessmentTx[T any](ctx context.Context, teacherID, id int64, status string, action func(*store.Queries) (T, error)) (T, error) {
	var result T
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		currentStatus, err := q.LockTeacherAssessment(ctx, store.LockTeacherAssessmentParams{ID: id, TeacherID: teacherID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if currentStatus != status {
			return fmt.Errorf("%w: assessment must be %s", ErrAssessmentState, status)
		}
		result, err = action(q)
		return err
	})
	return result, writeError(err)
}
