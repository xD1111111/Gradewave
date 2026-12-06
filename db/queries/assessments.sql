-- name: CreateAssessment :one
INSERT INTO assessments (offering_id, title, max_points)
VALUES ($1, $2, sqlc.arg(max_points)::text::numeric)
RETURNING id, offering_id, title, max_points::text AS max_points, status;

-- name: LockTeacherAssessment :one
SELECT a.status
FROM assessments AS a
JOIN course_offerings AS o ON o.id = a.offering_id
WHERE a.id = $1 AND o.teacher_id = $2
FOR UPDATE OF a;

-- name: ChangeAssessmentMaxPoints :one
UPDATE assessments SET max_points = sqlc.arg(max_points)::text::numeric
WHERE id = $1
RETURNING id, offering_id, title, max_points::text AS max_points, status;

-- name: OpenAssessment :one
UPDATE assessments SET status = 'open'
WHERE id = $1
RETURNING id, offering_id, title, max_points::text AS max_points, status;

-- name: DeleteAssessment :exec
DELETE FROM assessments WHERE id = $1;
