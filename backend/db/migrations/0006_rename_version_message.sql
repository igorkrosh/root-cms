-- +goose Up
-- The field identifies a version, not an arbitrary note. Rename it without
-- touching the stored values.
ALTER TABLE page_versions RENAME COLUMN message TO name;

-- +goose Down
ALTER TABLE page_versions RENAME COLUMN name TO message;
