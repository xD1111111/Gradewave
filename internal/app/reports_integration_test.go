package app

import (
	"fmt"
	"slices"
	"testing"

	"github.com/xD1111111/Gradewave/internal/reports"
)

func TestReports(t *testing.T) {
	pool := testDatabase(t)
	app := testApp(t, pool)
	seedCatalog(t, pool)
	execTestSQL(t, pool, `
		INSERT INTO course_offerings (course_id, group_id, teacher_id, academic_year, term)
		VALUES (1, 1, 1, 2026, 1), (2, 2, 2, 2026, 1), (3, 3, 3, 2026, 2), (1, 1, 1, 2026, 2),
		       (1, 1, 1, 2027, 1), (1, 1, 1, 2028, 1);
		INSERT INTO enrollments (offering_id, student_id) VALUES (1, 1), (1, 2), (2, 3), (3, 4), (4, 1), (5, 1), (6, 1);
		INSERT INTO assessments (offering_id, title, max_points, status)
		VALUES (1, 'Р1', 20, 'open'), (1, 'Р2', 30, 'open'), (2, 'Р3', 10, 'open'),
		       (3, 'Р4', 15, 'draft'), (4, 'Р5', 20, 'open'),
		       (5, 'A', 3, 'open'), (5, 'B', 300, 'open'),
		       (6, 'Below 60', 9999.99, 'open'), (6, 'At 60', 100, 'open'),
		       (6, 'Below 90', 9999.99, 'open'), (6, 'At 90', 100, 'open');
		INSERT INTO grades (assessment_id, enrollment_id, points)
		VALUES (1, 1, 18), (1, 2, 10), (2, 1, 24), (3, 3, 6), (5, 5, 0),
		       (6, 6, 1), (7, 6, 1.01),
		       (8, 7, 5999.99), (9, 7, 60), (10, 7, 8999.99), (11, 7, 90);
	`)
	const period = "?academic_year=2026&term=1"
	const secondTerm = "?academic_year=2026&term=2"
	const averages = "/reports/offering-averages"
	const passRates = "/reports/pass-rates"
	const distribution = "/reports/grade-distribution"
	const missing = "/reports/missing-grades"
	for _, path := range []string{averages, passRates, distribution, missing} {
		request(t, app, 0, "GET", path+period, "", 401)
		request(t, app, 4, "GET", path+period, "", 403)
		request(t, app, 1, "GET", path, "", 400)
	}
	averagesFor := func(token int, query string) []reports.OfferingAverageResponse {
		t.Helper()
		return decodeResponse[[]reports.OfferingAverageResponse](t, request(t, app, token, "GET", averages+query, "", 200))
	}
	rows := averagesFor(1, period)
	if len(rows) != 2 || rows[0].GradeCount != 3 || string(rows[0].AveragePercent) != "73.33" ||
		rows[1].GradeCount != 1 || string(rows[1].AveragePercent) != "60.00" {
		t.Fatalf("unexpected averages: %+v", rows)
	}
	for _, query := range []string{period + "&min_grades=2", period + "&teacher_id=2"} {
		token := 1
		if query == period+"&teacher_id=2" {
			token = 2
		}
		filtered := averagesFor(token, query)
		if len(filtered) != 1 || filtered[0].OfferingID != 1 {
			t.Fatalf("unexpected scoped averages for %s: %+v", query, filtered)
		}
	}
	zero := averagesFor(1, secondTerm)
	if len(zero) != 1 || zero[0].GradeCount != 1 || string(zero[0].AveragePercent) != "0.00" {
		t.Fatalf("zero was not counted: %+v", zero)
	}
	for _, test := range []struct {
		points string
		want   string
	}{{"1.00", "16.83"}, {"1.01", "16.84"}, {"1.02", "16.84"}} {
		execTestSQL(t, pool, fmt.Sprintf("UPDATE grades SET points = %s WHERE assessment_id = 7", test.points))
		exact := averagesFor(1, "?academic_year=2027&term=1&min_grades=2")
		if len(exact) != 1 || string(exact[0].AveragePercent) != test.want {
			t.Fatalf("unexpected rounding for %s: %+v, want %s", test.points, exact, test.want)
		}
	}
	pass := decodeResponse[[]reports.PassRateResponse](t, request(t, app, 1, "GET", passRates+period, "", 200))
	if len(pass) != 2 || pass[0].GradeCount != 3 || pass[0].PassingCount != 2 || string(pass[0].PassingPercent) != "66.67" ||
		pass[1].PassingCount != 1 || string(pass[1].PassingPercent) != "100.00" {
		t.Fatalf("unexpected pass rates: %+v", pass)
	}
	request(t, app, 1, "GET", passRates+period+"&threshold=100.01", "", 400)
	const edges = "?academic_year=2028&term=1"
	edgePass := decodeResponse[[]reports.PassRateResponse](t, request(t, app, 1, "GET", passRates+edges+"&threshold=90.00", "", 200))
	if len(edgePass) != 1 || edgePass[0].PassingCount != 1 || string(edgePass[0].PassingPercent) != "25.00" {
		t.Fatalf("incorrect threshold result near 90%%: %+v", edgePass)
	}
	for _, test := range []struct {
		query string
		token int
		want  []int64
	}{{period, 1, []int64{1, 2, 1}}, {period, 3, []int64{0, 1, 0}}, {edges, 1, []int64{1, 2, 1}}, {"?academic_year=2029&term=1", 1, []int64{0, 0, 0}}} {
		rows := decodeResponse[[]reports.GradeDistributionResponse](t, request(t, app, test.token, "GET", distribution+test.query, "", 200))
		var counts []int64
		var ranges []string
		for _, row := range rows {
			counts = append(counts, row.GradeCount)
			ranges = append(ranges, row.Range)
		}
		if !slices.Equal(counts, test.want) || !slices.Equal(ranges, []string{"[0; 60)", "[60; 90)", "[90; 100]"}) {
			t.Fatalf("unexpected distribution for %s: %+v", test.query, rows)
		}
	}
	ungraded := decodeResponse[[]reports.MissingGradesResponse](t, request(t, app, 1, "GET", missing+period, "", 200))
	if len(ungraded) != 1 || ungraded[0].StudentID != 2 || ungraded[0].MissingCount != 1 {
		t.Fatalf("unexpected ungraded work: %+v", ungraded)
	}
	for _, query := range []string{period, secondTerm} {
		empty := decodeResponse[[]reports.MissingGradesResponse](t, request(t, app, 3, "GET", missing+query, "", 200))
		if len(empty) != 0 {
			t.Fatalf("unexpected work for other teacher: %+v", empty)
		}
	}
	empty := decodeResponse[[]reports.MissingGradesResponse](t, request(t, app, 1, "GET", missing+secondTerm, "", 200))
	if len(empty) != 0 {
		t.Fatalf("zero grades and drafts must not be counted as missing: %+v", empty)
	}
}
