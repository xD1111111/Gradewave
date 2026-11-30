-- name: OfferingEnrollments :many
SELECT e.id, s.id AS student_id, s.student_number, s.full_name
FROM enrollments AS e
JOIN students AS s ON s.id = e.student_id
WHERE e.offering_id = $1
ORDER BY s.full_name, s.id;

-- name: OfferingAssessments :many
SELECT id, offering_id, title, max_score::text AS max_points, status
FROM assessments
WHERE offering_id = $1
ORDER BY title, id;

-- name: OfferingGrades :many
SELECT g.assessment_id, g.enrollment_id, g.points::text AS points, g.version, g.updated_at
FROM grades AS g
JOIN assessments AS a ON a.id = g.assessment_id
JOIN enrollments AS e ON e.id = g.enrollment_id AND e.offering_id = a.offering_id
WHERE a.offering_id = $1
ORDER BY g.assessment_id, g.enrollment_id;

-- name: StudentJournal :many
SELECT e.id AS enrollment_id, o.id AS offering_id, c.id AS course_id, c.title AS course_title,
    a.id AS assessment_id, a.title AS assessment_title, a.max_score::text AS max_points,
    coalesce(g.points::text, '')::text AS points, (g.enrollment_id IS NOT NULL)::boolean AS graded,
    g.feedback
FROM enrollments AS e
JOIN course_offerings AS o ON o.id = e.offering_id
JOIN courses AS c ON c.id = o.course_id
JOIN assessments AS a ON a.offering_id = o.id AND a.status = 'open'
LEFT JOIN grades AS g ON g.assessment_id = a.id AND g.enrollment_id = e.id
WHERE e.student_id = $1 AND o.academic_year = $2 AND o.term = $3
    AND (sqlc.narg(course_id)::bigint IS NULL OR o.course_id = sqlc.narg(course_id))
ORDER BY c.title, a.title, a.id
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);
