-- name: ListGroups :many
SELECT id, code FROM groups ORDER BY code, id;

-- name: CreateGroup :one
INSERT INTO groups (code) VALUES ($1) RETURNING id, code;

-- name: UpdateGroup :one
UPDATE groups SET code = $2 WHERE id = $1 RETURNING id, code;

-- name: ListStudents :many
SELECT id, group_id, student_number, full_name FROM students ORDER BY full_name, id;

-- name: CreateStudent :one
INSERT INTO students (group_id, student_number, full_name)
VALUES ($1, $2, $3) RETURNING id, group_id, student_number, full_name;

-- name: LockStudents :many
SELECT id, group_id FROM students
WHERE id = ANY(sqlc.arg(ids)::bigint[]) ORDER BY id FOR UPDATE;

-- name: StudentHasEnrollments :one
SELECT EXISTS (SELECT 1 FROM enrollments WHERE student_id = $1);

-- name: UpdateStudent :one
UPDATE students SET group_id = coalesce(sqlc.narg(group_id), group_id),
    student_number = coalesce(sqlc.narg(student_number), student_number),
    full_name = coalesce(sqlc.narg(full_name), full_name)
WHERE id = $1 RETURNING id, group_id, student_number, full_name;

-- name: ListTeachers :many
SELECT id, full_name, email FROM teachers ORDER BY full_name, id;

-- name: CreateTeacher :one
INSERT INTO teachers (full_name, email) VALUES ($1, $2) RETURNING id, full_name, email;

-- name: UpdateTeacher :one
UPDATE teachers SET full_name = coalesce(sqlc.narg(full_name), full_name), email = coalesce(sqlc.narg(email), email)
WHERE id = $1 RETURNING id, full_name, email;

-- name: ListCourses :many
SELECT id, code, title FROM courses ORDER BY title, id;

-- name: CreateCourse :one
INSERT INTO courses (code, title) VALUES ($1, $2) RETURNING id, code, title;

-- name: UpdateCourse :one
UPDATE courses SET code = coalesce(sqlc.narg(code), code), title = coalesce(sqlc.narg(title), title)
WHERE id = $1 RETURNING id, code, title;
