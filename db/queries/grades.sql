-- name: PointsWithinMaximum :one
SELECT (sqlc.arg(points)::text::numeric <= a.max_points)::boolean AS within_maximum
FROM assessments AS a
JOIN enrollments AS e ON e.offering_id = a.offering_id
WHERE a.id = sqlc.arg(assessment_id) AND e.id = sqlc.arg(enrollment_id);

-- name: CreateGrade :one
INSERT INTO grades (assessment_id, enrollment_id, points)
VALUES ($1, $2, sqlc.arg(points)::text::numeric)
RETURNING assessment_id, enrollment_id, points::text AS points, version, updated_at;

-- name: UpdateGrade :one
UPDATE grades
SET points = sqlc.arg(points)::text::numeric,
    version = version + 1,
    updated_at = clock_timestamp()
WHERE assessment_id = $1 AND enrollment_id = $2 AND version = $3
RETURNING assessment_id, enrollment_id, points::text AS points, version, updated_at;

-- name: GradeExists :one
SELECT EXISTS (
    SELECT 1 FROM grades WHERE assessment_id = $1 AND enrollment_id = $2
);
