-- name: OfferingGradeTotals :many
WITH totals AS (
    SELECT o.id AS offering_id, c.title AS course_title, gr.code AS group_code,
        (a.max_points * 100)::bigint AS max_cents,
        trunc(sum(g.points) * 100)::text AS total_cents, count(*) AS grade_count
    FROM course_offerings AS o
    JOIN courses AS c ON c.id = o.course_id
    JOIN groups AS gr ON gr.id = o.group_id
    JOIN assessments AS a ON a.offering_id = o.id
    JOIN grades AS g ON g.assessment_id = a.id
    JOIN enrollments AS e ON e.id = g.enrollment_id AND e.offering_id = o.id
    WHERE o.academic_year = $1 AND o.term = $2
        AND (sqlc.narg(teacher_id)::bigint IS NULL OR o.teacher_id = sqlc.narg(teacher_id))
    GROUP BY o.id, c.title, gr.code, a.max_points
), qualifying AS (
    SELECT offering_id, sum(grade_count)::bigint AS grade_count
    FROM totals
    GROUP BY offering_id
    HAVING sum(grade_count) >= sqlc.arg(min_grades)::bigint
)
SELECT t.offering_id, t.course_title, t.group_code, t.max_cents, t.total_cents, q.grade_count
FROM totals AS t
JOIN qualifying AS q ON q.offering_id = t.offering_id
ORDER BY t.group_code, t.course_title, t.offering_id;

-- name: PassRates :many
WITH counts AS (
    SELECT gr.id AS group_id, gr.code AS group_code, count(*) AS grade_count,
        count(*) FILTER (WHERE 100 * g.points >= sqlc.arg(threshold)::text::numeric * a.max_points) AS passing_count
    FROM course_offerings AS o
    JOIN groups AS gr ON gr.id = o.group_id
    JOIN assessments AS a ON a.offering_id = o.id
    JOIN grades AS g ON g.assessment_id = a.id
    JOIN enrollments AS e ON e.id = g.enrollment_id AND e.offering_id = o.id
    WHERE o.academic_year = $1 AND o.term = $2
        AND (sqlc.narg(teacher_id)::bigint IS NULL OR o.teacher_id = sqlc.narg(teacher_id))
    GROUP BY gr.id, gr.code
)
SELECT group_id, group_code, grade_count, passing_count,
    round(100.0 * passing_count / grade_count, 2)::text AS passing_percent
FROM counts
ORDER BY group_code, group_id;

-- name: GradeDistribution :many
WITH ranges AS (
    SELECT 1 AS bucket, '[0; 60)'::text AS label
    UNION ALL SELECT 2, '[60; 90)'::text
    UNION ALL SELECT 3, '[90; 100]'::text
), counts AS (
    SELECT CASE WHEN 100 * g.points < 60 * a.max_points THEN 1
                WHEN 100 * g.points < 90 * a.max_points THEN 2
                ELSE 3 END AS bucket,
        count(*) AS grade_count
    FROM course_offerings AS o
    JOIN assessments AS a ON a.offering_id = o.id
    JOIN grades AS g ON g.assessment_id = a.id
    JOIN enrollments AS e ON e.id = g.enrollment_id AND e.offering_id = o.id
    WHERE o.academic_year = $1 AND o.term = $2
        AND (sqlc.narg(teacher_id)::bigint IS NULL OR o.teacher_id = sqlc.narg(teacher_id))
    GROUP BY 1
)
SELECT ranges.label::text AS range, coalesce(counts.grade_count, 0)::bigint AS grade_count
FROM ranges
LEFT JOIN counts USING (bucket)
ORDER BY ranges.bucket;

-- name: MissingGrades :many
SELECT s.id AS student_id, s.full_name, o.id AS offering_id, c.title AS course_title,
    gr.code AS group_code, count(*) AS missing_count
FROM course_offerings AS o
JOIN courses AS c ON c.id = o.course_id
JOIN groups AS gr ON gr.id = o.group_id
JOIN enrollments AS e ON e.offering_id = o.id
JOIN students AS s ON s.id = e.student_id
JOIN assessments AS a ON a.offering_id = o.id AND a.status = 'open'
LEFT JOIN grades AS g ON g.assessment_id = a.id AND g.enrollment_id = e.id
WHERE o.academic_year = $1 AND o.term = $2 AND g.enrollment_id IS NULL
    AND (sqlc.narg(teacher_id)::bigint IS NULL OR o.teacher_id = sqlc.narg(teacher_id))
GROUP BY s.id, o.id, c.title, gr.code
ORDER BY gr.code, c.title, s.full_name, o.id, s.id;
