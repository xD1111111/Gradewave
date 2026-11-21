-- name: CreateAssessment :one
INSERT INTO assessments (offering_id, title, max_score)
VALUES ($1, $2, sqlc.arg(max_points)::text::numeric)
RETURNING id, offering_id, title, max_score::text AS max_points, status;
