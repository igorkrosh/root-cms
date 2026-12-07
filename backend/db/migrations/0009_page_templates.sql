-- +goose Up
-- Page templates fix the block structure of a page. A template is the identity;
-- its versions are immutable snapshots of the ordered slots. A page pins a
-- version, so editing a template changes pages only through an explicit
-- roll-out.

CREATE TABLE page_templates (
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
	site_id uuid NOT NULL REFERENCES sites (id) ON DELETE CASCADE,
	name text NOT NULL CHECK (length(btrim(name)) > 0),
	-- No foreign key: page_template_versions points back at page_templates, and
	-- a cyclic constraint would fight the cascade. The service moves the pointer
	-- only to a version of the same template.
	current_version_id uuid,
	created_by uuid REFERENCES users (id) ON DELETE SET NULL,
	created_at timestamptz NOT NULL DEFAULT now(),
	updated_at timestamptz NOT NULL DEFAULT now(),
	UNIQUE (site_id, name),
	UNIQUE (id, site_id)
);

CREATE TABLE page_template_versions (
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
	site_id uuid NOT NULL,
	template_id uuid NOT NULL,
	-- A code layout name from theme/layouts, never markup.
	layout text NOT NULL DEFAULT 'base' CHECK (length(btrim(layout)) > 0),
	-- The ordered slots: [{"slot_id": "...", "type": "hero", "label": "..."}].
	blocks jsonb NOT NULL DEFAULT '[]'::jsonb,
	created_by uuid REFERENCES users (id) ON DELETE SET NULL,
	actor_kind text NOT NULL CHECK (actor_kind IN ('human', 'agent', 'mcp')),
	created_at timestamptz NOT NULL DEFAULT now(),
	FOREIGN KEY (template_id, site_id) REFERENCES page_templates (id, site_id) ON DELETE CASCADE,
	UNIQUE (id, site_id)
);

CREATE INDEX page_template_versions_template_id_idx
	ON page_template_versions (template_id, created_at DESC, id);

CREATE TABLE page_template_rollouts (
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
	site_id uuid NOT NULL,
	template_id uuid NOT NULL,
	version_id uuid NOT NULL REFERENCES page_template_versions (id) ON DELETE CASCADE,
	status text NOT NULL DEFAULT 'queued'
		CHECK (status IN ('queued', 'running', 'completed', 'failed')),
	total integer NOT NULL DEFAULT 0 CHECK (total >= 0),
	processed integer NOT NULL DEFAULT 0 CHECK (processed >= 0),
	skipped integer NOT NULL DEFAULT 0 CHECK (skipped >= 0),
	failed integer NOT NULL DEFAULT 0 CHECK (failed >= 0),
	error text NOT NULL DEFAULT '',
	created_by uuid REFERENCES users (id) ON DELETE SET NULL,
	created_at timestamptz NOT NULL DEFAULT now(),
	updated_at timestamptz NOT NULL DEFAULT now(),
	FOREIGN KEY (template_id, site_id) REFERENCES page_templates (id, site_id) ON DELETE CASCADE
);

CREATE INDEX page_template_rollouts_template_id_idx
	ON page_template_rollouts (template_id, created_at DESC);
-- Only one roll-out per template may be queued or running at a time.
CREATE UNIQUE INDEX page_template_rollouts_one_active_idx
	ON page_template_rollouts (template_id) WHERE status IN ('queued', 'running');

ALTER TABLE page_templates ENABLE ROW LEVEL SECURITY;
ALTER TABLE page_templates FORCE ROW LEVEL SECURITY;
CREATE POLICY page_templates_scope ON page_templates
	USING (site_id = nullif(current_setting('app.site_id', true), '')::uuid);

ALTER TABLE page_template_versions ENABLE ROW LEVEL SECURITY;
ALTER TABLE page_template_versions FORCE ROW LEVEL SECURITY;
CREATE POLICY page_template_versions_scope ON page_template_versions
	USING (site_id = nullif(current_setting('app.site_id', true), '')::uuid);

ALTER TABLE page_template_rollouts ENABLE ROW LEVEL SECURITY;
ALTER TABLE page_template_rollouts FORCE ROW LEVEL SECURITY;
CREATE POLICY page_template_rollouts_scope ON page_template_rollouts
	USING (site_id = nullif(current_setting('app.site_id', true), '')::uuid);

ALTER TABLE pages ADD COLUMN template_id uuid;
ALTER TABLE pages ADD CONSTRAINT pages_template_fk
	FOREIGN KEY (template_id, site_id) REFERENCES page_templates (id, site_id)
	ON DELETE RESTRICT;
CREATE INDEX pages_template_id_idx ON pages (template_id);

ALTER TABLE page_versions ADD COLUMN template_version_id uuid;
ALTER TABLE page_versions ADD CONSTRAINT page_versions_template_version_fk
	FOREIGN KEY (template_version_id, site_id) REFERENCES page_template_versions (id, site_id)
	ON DELETE RESTRICT;
CREATE INDEX page_versions_template_version_id_idx ON page_versions (template_version_id);

-- The code layout this version renders through, pinned when the version is
-- created or rolled out. Free-form pages use the base layout.
ALTER TABLE page_versions ADD COLUMN layout text NOT NULL DEFAULT 'base'
	CHECK (length(btrim(layout)) > 0);

-- Content for slots that the pinned template version does not contain. It is
-- never rendered; a later roll-out moves it back when the slot returns.
ALTER TABLE page_versions ADD COLUMN orphan_blocks jsonb NOT NULL DEFAULT '[]'::jsonb;

-- +goose Down
DROP INDEX page_versions_template_version_id_idx;
ALTER TABLE page_versions DROP CONSTRAINT page_versions_template_version_fk;
ALTER TABLE page_versions DROP COLUMN orphan_blocks;
ALTER TABLE page_versions DROP COLUMN layout;
ALTER TABLE page_versions DROP COLUMN template_version_id;

DROP INDEX pages_template_id_idx;
ALTER TABLE pages DROP CONSTRAINT pages_template_fk;
ALTER TABLE pages DROP COLUMN template_id;

DROP TABLE page_template_rollouts;
DROP TABLE page_template_versions;
DROP TABLE page_templates;
