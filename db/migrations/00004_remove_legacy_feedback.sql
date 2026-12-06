-- +goose Up
LOCK TABLE grades IN ACCESS EXCLUSIVE MODE;
LOCK TABLE grade_feedback IN SHARE MODE;

-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM grades AS g
        WHERE btrim(g.feedback) <> ''
          AND NOT EXISTS (
              SELECT 1
              FROM grade_feedback AS f
              WHERE f.enrollment_id = g.enrollment_id
                AND f.assessment_id = g.assessment_id
                AND f.body = g.feedback
                AND f.created_at IS NULL
          )
    ) THEN
        RAISE EXCEPTION 'Legacy grade feedback did not migrate completely';
    END IF;
END;
$$;
-- +goose StatementEnd

ALTER TABLE grades DROP COLUMN feedback;

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    RAISE EXCEPTION 'Cannot restore the legacy single-comment schema';
END;
$$;
-- +goose StatementEnd
