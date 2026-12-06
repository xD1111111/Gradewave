-- +goose Up
ALTER TABLE assessments RENAME COLUMN max_score TO max_points;

-- +goose Down
ALTER TABLE assessments RENAME COLUMN max_points TO max_score;
