-- name: CreateOffering :one
INSERT INTO course_offerings (course_id, group_id, teacher_id, academic_year, term)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, course_id, group_id, teacher_id, academic_year, term;

-- name: OfferingGroup :one
SELECT group_id FROM course_offerings WHERE id = $1;

-- name: TeacherOwnsOffering :one
SELECT EXISTS (
    SELECT 1 FROM course_offerings WHERE id = $1 AND teacher_id = $2
);

-- name: CreateEnrollment :one
INSERT INTO enrollments (offering_id, student_id)
VALUES ($1, $2)
RETURNING id, offering_id, student_id, enrolled_at;

-- name: TeacherOfferings :many
SELECT o.id, o.academic_year, o.term, c.id AS course_id, c.title AS course_title,
    g.id AS group_id, g.code AS group_code
FROM course_offerings AS o
JOIN courses AS c ON c.id = o.course_id
JOIN groups AS g ON g.id = o.group_id
WHERE o.teacher_id = $1 AND o.academic_year = $2 AND o.term = $3
    AND (sqlc.narg(group_id)::bigint IS NULL OR o.group_id = sqlc.narg(group_id))
ORDER BY g.code, c.title, o.id
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: StudentOfferings :many
SELECT o.id, o.academic_year, o.term, c.id AS course_id, c.title AS course_title
FROM enrollments AS e
JOIN course_offerings AS o ON o.id = e.offering_id
JOIN courses AS c ON c.id = o.course_id
WHERE e.student_id = $1 AND o.academic_year = $2 AND o.term = $3
ORDER BY c.title, o.id
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);
