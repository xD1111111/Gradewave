package journal

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/xD1111111/Gradewave/internal/store"
)

type TeacherJournal struct {
	Enrollments []store.OfferingEnrollmentsRow
	Assessments []store.OfferingAssessmentsRow
	Grades      []store.OfferingGradesRow
}

func (r *SqlcRepository) TeacherJournal(ctx context.Context, teacherID, offeringID int64) (TeacherJournal, error) {
	var result TeacherJournal
	err := pgx.BeginTxFunc(ctx, r.db, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		owns, err := q.TeacherOwnsOffering(ctx, store.TeacherOwnsOfferingParams{ID: offeringID, TeacherID: teacherID})
		if err != nil {
			return err
		}
		if !owns {
			return ErrOfferingNotFound
		}
		if result.Enrollments, err = q.OfferingEnrollments(ctx, offeringID); err != nil {
			return err
		}
		if result.Assessments, err = q.OfferingAssessments(ctx, offeringID); err != nil {
			return err
		}
		result.Grades, err = q.OfferingGrades(ctx, offeringID)
		return err
	})
	return result, err
}

func (r *SqlcRepository) StudentJournal(ctx context.Context, input store.StudentJournalParams) ([]store.StudentJournalRow, error) {
	return r.q.StudentJournal(ctx, input)
}
