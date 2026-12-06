-- name: AddFeedback :one
INSERT INTO grade_feedback (enrollment_id, assessment_id, body)
SELECT g.enrollment_id, g.assessment_id, sqlc.arg(body)::text
FROM grades AS g
JOIN enrollments AS e ON e.id = g.enrollment_id
JOIN assessments AS a ON a.id = g.assessment_id AND a.offering_id = e.offering_id
WHERE g.enrollment_id = sqlc.arg(enrollment_id) AND g.assessment_id = sqlc.arg(assessment_id)
RETURNING id, enrollment_id, assessment_id, body, created_at;

-- name: PageFeedback :many
SELECT f.id, f.enrollment_id, f.assessment_id, f.body, f.created_at
FROM grade_feedback AS f
JOIN enrollments AS e ON e.id = f.enrollment_id
WHERE e.student_id = $1 AND f.assessment_id = ANY(sqlc.arg(assessment_ids)::bigint[])
ORDER BY f.id;
