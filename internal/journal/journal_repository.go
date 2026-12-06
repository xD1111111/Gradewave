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

type StudentJournalEntry struct {
	store.StudentJournalRow
	Feedback []store.GradeFeedback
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

func (r *SqlcRepository) StudentJournal(ctx context.Context, input store.StudentJournalParams) ([]StudentJournalEntry, error) {
	var result []StudentJournalEntry
	err := pgx.BeginTxFunc(ctx, r.db, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		rows, err := q.StudentJournal(ctx, input)
		if err != nil {
			return err
		}
		result = make([]StudentJournalEntry, len(rows))
		assessmentIDs := make([]int64, 0, len(rows))
		byGrade := make(map[store.GradeExistsParams]int, len(rows))
		for i, row := range rows {
			result[i].StudentJournalRow = row
			if row.Graded {
				assessmentIDs = append(assessmentIDs, row.AssessmentID)
				key := store.GradeExistsParams{AssessmentID: row.AssessmentID, EnrollmentID: row.EnrollmentID}
				byGrade[key] = i
			}
		}
		if len(assessmentIDs) == 0 {
			return nil
		}
		feedback, err := q.PageFeedback(ctx, store.PageFeedbackParams{StudentID: input.StudentID, AssessmentIds: assessmentIDs})
		if err != nil {
			return err
		}
		for _, comment := range feedback {
			key := store.GradeExistsParams{AssessmentID: comment.AssessmentID, EnrollmentID: comment.EnrollmentID}
			if i, ok := byGrade[key]; ok {
				result[i].Feedback = append(result[i].Feedback, comment)
			}
		}
		return nil
	})
	return result, err
}
