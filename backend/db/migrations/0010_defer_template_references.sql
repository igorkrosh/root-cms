-- +goose Up
-- Site deletion cascades pages and page templates in one statement. The template
-- references on pages and page versions must be checked after both cascades
-- have run, so they do not depend on trigger order.
ALTER TABLE pages DROP CONSTRAINT pages_template_fk;
ALTER TABLE pages ADD CONSTRAINT pages_template_fk
	FOREIGN KEY (template_id, site_id) REFERENCES page_templates (id, site_id)
	ON DELETE RESTRICT
	DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE page_versions DROP CONSTRAINT page_versions_template_version_fk;
ALTER TABLE page_versions ADD CONSTRAINT page_versions_template_version_fk
	FOREIGN KEY (template_version_id, site_id)
	REFERENCES page_template_versions (id, site_id)
	ON DELETE RESTRICT
	DEFERRABLE INITIALLY DEFERRED;

-- +goose Down
ALTER TABLE page_versions DROP CONSTRAINT page_versions_template_version_fk;
ALTER TABLE page_versions ADD CONSTRAINT page_versions_template_version_fk
	FOREIGN KEY (template_version_id, site_id)
	REFERENCES page_template_versions (id, site_id)
	ON DELETE RESTRICT;

ALTER TABLE pages DROP CONSTRAINT pages_template_fk;
ALTER TABLE pages ADD CONSTRAINT pages_template_fk
	FOREIGN KEY (template_id, site_id) REFERENCES page_templates (id, site_id)
	ON DELETE RESTRICT;
