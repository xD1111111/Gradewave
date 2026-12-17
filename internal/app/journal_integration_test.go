package app

import (
	"fmt"
	"slices"
	"testing"

	"github.com/xD1111111/Gradewave/internal/catalog"
	"github.com/xD1111111/Gradewave/internal/journal"
)

func TestCatalogAndOfferings(t *testing.T) {
	pool := testDatabase(t)
	app := testApp(t, pool)
	seedCatalog(t, pool)
	request(t, app, 0, "GET", "/health", "", 200)
	request(t, app, 0, "GET", "/admin/groups", "", 401)
	request(t, app, 2, "GET", "/admin/groups", "", 403)

	cases := []struct {
		resource string
		create   string
		update   string
	}{
		{"groups", `{"code":"  im-14  "}`, `{"code":" im-15 "}`},
		{"students", `{"group_id":1,"student_number":" s5 ","full_name":" Student Five "}`, `{"full_name":" Student 5 "}`},
		{"teachers", `{"full_name":"Teacher Four","email":" FOUR@example.test "}`, `{"email":"t4@example.test"}`},
		{"courses", `{"code":"OS","title":" Operating Systems "}`, `{"title":"Systems"}`},
	}
	for _, test := range cases {
		t.Run(test.resource, func(t *testing.T) {
			path := "/admin/" + test.resource
			data := request(t, app, 1, "POST", path, test.create, 201)
			created := decodeResponse[struct {
				ID int64 `json:"id"`
			}](t, data)
			request(t, app, 1, "POST", path, test.create, 409)
			request(t, app, 1, "PATCH", fmt.Sprintf("%s/%d", path, created.ID), test.update, 200)
			request(t, app, 1, "PATCH", path+"/9999", test.update, 404)
			request(t, app, 1, "GET", path, "", 200)
		})
	}
	groups := decodeResponse[[]catalog.GroupResponse](t, request(t, app, 1, "GET", "/admin/groups", "", 200))
	if !slices.ContainsFunc(groups, func(group catalog.GroupResponse) bool { return group.Code == "IM-15" }) {
		t.Fatalf("updated normalized group missing: %+v", groups)
	}
	requireErrorCode(t, request(t, app, 1, "POST", "/admin/groups", `{"code":"one","code":"two"}`, 400), "invalid_request")
	request(t, app, 1, "PATCH", "/admin/students/2", `{"group_id":2}`, 200)
	request(t, app, 1, "PATCH", "/admin/students/2", `{"group_id":1}`, 200)

	const path = "/admin/offerings"
	const offering = `{"course_id":1,"group_id":1,"teacher_id":1,"academic_year":2026,"term":1,
		"student_ids":[1],"assessments":[{"title":"Lab 1","max_points":10},{"title":"Lab 2","max_points":20}]}`
	requireErrorCode(t, request(t, app, 1, "POST", path, `{"course_id":1,"group_id":1,"teacher_id":1,"academic_year":2026,"term":1,"student_ids":[3],"assessments":[{"title":"Lab","max_points":10}]}`, 400), "student_group_mismatch")
	execTestSQL(t, pool, `
		CREATE FUNCTION reject_lab_2() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			RAISE EXCEPTION 'controlled assessment insert failure';
		END;
		$$;
		CREATE TRIGGER reject_lab_2 BEFORE INSERT ON assessments
		FOR EACH ROW WHEN (NEW.title = 'Lab 2') EXECUTE FUNCTION reject_lab_2();
	`)
	request(t, app, 1, "POST", path, offering, 500)
	var unchanged bool
	err := pool.QueryRow(t.Context(), `SELECT NOT EXISTS (SELECT 1 FROM course_offerings)
		AND NOT EXISTS (SELECT 1 FROM enrollments) AND NOT EXISTS (SELECT 1 FROM assessments)`).Scan(&unchanged)
	if err != nil || !unchanged {
		t.Fatalf("failed creation left data: unchanged=%t, err=%v", unchanged, err)
	}
	execTestSQL(t, pool, "DROP TRIGGER reject_lab_2 ON assessments")
	created := decodeResponse[journal.CreateOfferingResponse](t, request(t, app, 1, "POST", path, offering, 201))
	if len(created.Enrollments) != 1 || len(created.Assessments) != 2 || created.Assessments[1].Status != "draft" {
		t.Fatalf("unexpected offering: %+v", created)
	}
	request(t, app, 1, "POST", path, offering, 409)
	enroll := fmt.Sprintf("%s/%d/enrollments", path, created.Offering.ID)
	request(t, app, 1, "POST", enroll, `{"student_id":1}`, 409)
	request(t, app, 1, "POST", enroll, `{"student_id":3}`, 400)
	request(t, app, 1, "POST", enroll, `{"student_id":2}`, 201)
	request(t, app, 1, "PATCH", "/admin/students/2", `{"group_id":2}`, 409)
	request(t, app, 1, "POST", path+"/9999/enrollments", `{"student_id":2}`, 404)
	const period = "?academic_year=2026&term=1"
	teacher := decodeResponse[[]journal.TeacherOfferingResponse](t, request(t, app, 2, "GET", "/teacher/offerings"+period, "", 200))
	student := decodeResponse[[]journal.StudentOfferingResponse](t, request(t, app, 5, "GET", "/student/offerings"+period, "", 200))
	other := decodeResponse[[]journal.TeacherOfferingResponse](t, request(t, app, 3, "GET", "/teacher/offerings"+period, "", 200))
	if len(teacher) != 1 || len(student) != 1 || len(other) != 0 || teacher[0].ID != created.Offering.ID || student[0].ID != created.Offering.ID {
		t.Fatalf("unexpected visibility: teacher=%v, student=%v, other=%v", teacher, student, other)
	}
}

func TestGradesAndJournal(t *testing.T) {
	pool := testDatabase(t)
	app := testApp(t, pool)
	seedCatalog(t, pool)
	execTestSQL(t, pool, `
		INSERT INTO course_offerings (course_id, group_id, teacher_id, academic_year, term)
		VALUES (1, 1, 1, 2026, 1), (2, 2, 2, 2026, 1);
		INSERT INTO enrollments (offering_id, student_id) VALUES (1, 1), (1, 2), (2, 3);
	`)
	const assessments = "/teacher/offerings/1/assessments"
	request(t, app, 3, "POST", assessments, `{"title":"Lab","max_points":10}`, 404)
	work := decodeResponse[journal.AssessmentResponse](t, request(t, app, 2, "POST", assessments, `{"title":" Lab ","max_points":10}`, 201))
	path := fmt.Sprintf("/teacher/assessments/%d", work.ID)
	grade := path + "/grades/1"
	request(t, app, 2, "POST", grade, `{"points":1}`, 409)
	request(t, app, 2, "PATCH", path, `{"max_points":9.99}`, 200)
	request(t, app, 3, "POST", path+"/open", "", 404)
	request(t, app, 2, "POST", path+"/open", "", 200)
	request(t, app, 2, "PATCH", path, `{"max_points":10}`, 409)
	request(t, app, 2, "DELETE", path, "", 409)
	request(t, app, 3, "POST", grade, `{"points":0}`, 404)
	request(t, app, 2, "POST", path+"/grades/3", `{"points":0}`, 404)
	requireErrorCode(t, request(t, app, 2, "POST", grade, `{"points":10}`, 400), "points_exceed_maximum")
	request(t, app, 2, "POST", grade, `{"points":0.001}`, 400)
	request(t, app, 2, "PATCH", grade, `{"points":1,"version":1}`, 404)
	request(t, app, 2, "POST", grade+"/feedback", `{"body":"No grade"}`, 404)
	request(t, app, 2, "POST", grade, `{"points":0}`, 201)
	request(t, app, 2, "POST", grade, `{"points":0}`, 409)
	request(t, app, 2, "POST", grade+"/feedback", `{"body":"   "}`, 400)
	request(t, app, 3, "POST", grade+"/feedback", `{"body":"Wrong teacher"}`, 404)
	request(t, app, 2, "POST", grade+"/feedback", `{"body":" First "}`, 201)
	request(t, app, 2, "POST", grade+"/feedback", `{"body":"Second"}`, 201)

	const studentJournal = "/student/journal?academic_year=2026&term=1"
	own := decodeResponse[[]journal.StudentJournalResponse](t, request(t, app, 4, "GET", studentJournal, "", 200))
	other := decodeResponse[[]journal.StudentJournalResponse](t, request(t, app, 5, "GET", studentJournal, "", 200))
	if len(own) != 1 || !own[0].Graded || string(own[0].Points) != "0.00" || len(own[0].Feedback) != 2 || own[0].Feedback[0].Body != "First" {
		t.Fatalf("zero grade or feedback missing: %+v", own)
	}
	if len(other) != 1 || other[0].Graded || string(other[0].Points) != "null" || len(other[0].Feedback) != 0 {
		t.Fatalf("unexpected grade or feedback for another student: %+v", other)
	}

	type updateResult struct {
		status int
		data   []byte
		err    error
	}
	results := make(chan updateResult, 2)
	start := make(chan struct{})
	for _, body := range []string{`{"points":2,"version":1}`, `{"points":3,"version":1}`} {
		go func() {
			<-start
			status, data, err := sendRequest(app, 2, "PATCH", grade, body)
			results <- updateResult{status: status, data: data, err: err}
		}()
	}
	close(start)
	var statuses []int
	for range 2 {
		result := <-results
		if result.err != nil {
			t.Fatal(result.err)
		}
		statuses = append(statuses, result.status)
		if result.status == 409 {
			requireErrorCode(t, result.data, "grade_version_conflict")
		}
	}
	slices.Sort(statuses)
	if !slices.Equal(statuses, []int{200, 409}) {
		t.Fatalf("concurrent updates returned %v, want [200 409]", statuses)
	}
	const teacherJournal = "/teacher/offerings/1/journal"
	request(t, app, 3, "GET", teacherJournal, "", 404)
	view := decodeResponse[journal.TeacherJournalResponse](t, request(t, app, 2, "GET", teacherJournal, "", 200))
	if len(view.Grades) != 1 || view.Grades[0].Version != 2 {
		t.Fatalf("expected one committed update: %+v", view.Grades)
	}
	draft := decodeResponse[journal.AssessmentResponse](t, request(t, app, 2, "POST", assessments, `{"title":"Draft","max_points":1}`, 201))
	request(t, app, 2, "DELETE", fmt.Sprintf("/teacher/assessments/%d", draft.ID), "", 204)
}
