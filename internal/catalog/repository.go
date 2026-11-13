package catalog

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xD1111111/Gradewave/internal/store"
)

var (
	ErrNotFound               = errors.New("record not found")
	ErrDuplicate              = errors.New("record already exists")
	ErrReferenceNotFound      = errors.New("referenced record does not exist")
	ErrInvalidRecord          = errors.New("invalid record")
	ErrStudentAlreadyEnrolled = errors.New("cannot change a student's group after enrollment")
)

type SqlcRepository struct {
	db *pgxpool.Pool
	q  *store.Queries
}

func NewSqlcRepository(db *pgxpool.Pool) *SqlcRepository {
	return new(SqlcRepository{db: db, q: store.New(db)})
}

func (r *SqlcRepository) ListGroups(ctx context.Context) ([]store.Group, error) {
	return r.q.ListGroups(ctx)
}

func (r *SqlcRepository) CreateGroup(ctx context.Context, code string) (store.Group, error) {
	group, err := r.q.CreateGroup(ctx, code)
	return group, writeError(err)
}

func (r *SqlcRepository) UpdateGroup(ctx context.Context, id int64, code string) (store.Group, error) {
	group, err := r.q.UpdateGroup(ctx, store.UpdateGroupParams{ID: id, Code: code})
	return group, writeError(err)
}

func (r *SqlcRepository) ListStudents(ctx context.Context) ([]store.Student, error) {
	return r.q.ListStudents(ctx)
}

func (r *SqlcRepository) CreateStudent(
	ctx context.Context, groupID int64, number, name string,
) (store.Student, error) {
	student, err := r.q.CreateStudent(ctx, store.CreateStudentParams{
		GroupID: groupID, StudentNumber: number, FullName: name,
	})
	return student, writeError(err)
}

func (r *SqlcRepository) UpdateStudent(
	ctx context.Context, id int64, groupID *int64, number, name *string,
) (store.Student, error) {
	params := store.UpdateStudentParams{ID: id, StudentNumber: nullableText(number), FullName: nullableText(name)}
	if groupID == nil {
		student, err := r.q.UpdateStudent(ctx, params)
		return student, writeError(err)
	}
	params.GroupID = pgtype.Int8{Int64: *groupID, Valid: true}
	var student store.Student
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		rows, err := q.LockStudents(ctx, []int64{id})
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return ErrNotFound
		}
		if rows[0].GroupID != *groupID {
			enrolled, err := q.StudentHasEnrollments(ctx, id)
			if err != nil {
				return err
			}
			if enrolled {
				return ErrStudentAlreadyEnrolled
			}
		}
		student, err = q.UpdateStudent(ctx, params)
		return err
	})
	return student, writeError(err)
}

func (r *SqlcRepository) ListTeachers(ctx context.Context) ([]store.Teacher, error) {
	return r.q.ListTeachers(ctx)
}

func (r *SqlcRepository) CreateTeacher(ctx context.Context, name, email string) (store.Teacher, error) {
	teacher, err := r.q.CreateTeacher(ctx, store.CreateTeacherParams{FullName: name, Email: email})
	return teacher, writeError(err)
}

func (r *SqlcRepository) UpdateTeacher(ctx context.Context, id int64, name, email *string) (store.Teacher, error) {
	teacher, err := r.q.UpdateTeacher(ctx, store.UpdateTeacherParams{
		ID: id, FullName: nullableText(name), Email: nullableText(email),
	})
	return teacher, writeError(err)
}

func (r *SqlcRepository) ListCourses(ctx context.Context) ([]store.Course, error) {
	return r.q.ListCourses(ctx)
}

func (r *SqlcRepository) CreateCourse(ctx context.Context, code, title string) (store.Course, error) {
	course, err := r.q.CreateCourse(ctx, store.CreateCourseParams{Code: code, Title: title})
	return course, writeError(err)
}

func (r *SqlcRepository) UpdateCourse(ctx context.Context, id int64, code, title *string) (store.Course, error) {
	course, err := r.q.UpdateCourse(ctx, store.UpdateCourseParams{
		ID: id, Code: nullableText(code), Title: nullableText(title),
	})
	return course, writeError(err)
}

func nullableText(value *string) pgtype.Text {
	if value == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *value, Valid: true}
}

func writeError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.Code {
		case "23505":
			return ErrDuplicate
		case "23503":
			return ErrReferenceNotFound
		case "23514", "23502", "22001", "22003", "22021":
			return ErrInvalidRecord
		}
	}
	return err
}
