-- +goose Up
-- Version names are optional editor labels; the immutable structure and the
-- current pointer are unchanged. Existing versions keep an empty name.
ALTER TABLE page_template_versions ADD COLUMN name text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE page_template_versions DROP COLUMN name;
