package app

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/xD1111111/Gradewave/db/migrations"
	"github.com/xD1111111/Gradewave/internal/journal"
	"github.com/xD1111111/Gradewave/internal/store"
)

func TestMigrateExistingGrades(t *testing.T) {
	pool := testDatabase(t)
	db := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() { _ = db.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(t.Context(), 1); err != nil {
		t.Fatal(err)
	}
	seedCatalog(t, pool)
	execTestSQL(t, pool, `
		INSERT INTO course_offerings (course_id, group_id, teacher_id, academic_year, term) VALUES (1, 1, 1, 2026, 1);
		INSERT INTO enrollments (offering_id, student_id) VALUES (1, 1), (1, 2);
		INSERT INTO assessments (offering_id, title, max_score, status) VALUES (1, 'Lab', 10.25, 'open');
		INSERT INTO grades (assessment_id, enrollment_id, points, feedback, version)
		VALUES (1, 1, 0, '  Legacy feedback  ', 3), (1, 2, 9.75, '   ', 1);
	`)
	if _, err := provider.UpTo(t.Context(), 3); err != nil {
		t.Fatal(err)
	}
	execTestSQL(t, pool, "UPDATE grades SET feedback = 'late change' WHERE enrollment_id = 1")
	err = store.Migrate(t.Context(), pool)
	if err == nil || !strings.Contains(err.Error(), "Legacy grade feedback did not migrate completely") {
		t.Fatalf("migration did not reject a changed legacy comment: %v", err)
	}
	var legacy string
	err = pool.QueryRow(t.Context(), "SELECT feedback FROM grades WHERE enrollment_id = 1").Scan(&legacy)
	if err != nil || legacy != "late change" {
		t.Fatalf("legacy column changed during rollback: %q, %v", legacy, err)
	}
	execTestSQL(t, pool, "UPDATE grades SET feedback = '  Legacy feedback  ' WHERE enrollment_id = 1")
	app := testApp(t, pool)
	var removed bool
	err = pool.QueryRow(t.Context(), `SELECT NOT EXISTS (SELECT 1 FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = 'grades' AND column_name = 'feedback')`).Scan(&removed)
	if err != nil || !removed {
		t.Fatalf("legacy column remains after migration: %t, %v", removed, err)
	}
	const path = "/teacher/assessments/1/grades/1/feedback"
	created := decodeResponse[journal.FeedbackResponse](t, request(t, app, 2, "POST", path, `{"body":"New feedback"}`, 201))
	const view = "/student/journal?academic_year=2026&term=1"
	rows := decodeResponse[[]journal.StudentJournalResponse](t, request(t, app, 4, "GET", view, "", 200))
	if len(rows) != 1 || string(rows[0].Points) != "0.00" || string(rows[0].MaxPoints) != "10.25" || len(rows[0].Feedback) != 2 ||
		rows[0].Feedback[0].Body != "  Legacy feedback  " || rows[0].Feedback[0].CreatedAt != nil ||
		rows[0].Feedback[1].ID != created.ID || rows[0].Feedback[1].CreatedAt == nil {
		t.Fatalf("migration did not preserve grades and comments: %+v", rows)
	}
	uncommented := decodeResponse[[]journal.StudentJournalResponse](t, request(t, app, 5, "GET", view, "", 200))
	if len(uncommented) != 1 || string(uncommented[0].Points) != "9.75" || len(uncommented[0].Feedback) != 0 {
		t.Fatalf("migration changed unrelated student data: %+v", uncommented)
	}
}
