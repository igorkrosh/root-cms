-- +goose Up
-- Clean rewrite of page storage. The old tables only ever held draft noise and
-- the current published pointer; there is no valuable data to migrate. This
-- migration drops them and creates:
--   pages         — identity and the published pointer
--   page_drafts   — one mutable working copy per user
--   page_versions — immutable explicit versions and publish anchors
--
-- No data is copied. Back up the database before applying this migration.

DROP TABLE IF EXISTS page_revisions;
DROP TABLE IF EXISTS pages;

CREATE TABLE pages (
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
	site_id uuid NOT NULL REFERENCES sites (id) ON DELETE CASCADE,
	path text NOT NULL CHECK (length(path) > 0 AND left(path, 1) = '/'),
	created_by uuid REFERENCES users (id) ON DELETE SET NULL,
	-- No foreign key: deleting a page cascades its versions, and a cyclic
	-- ON DELETE SET NULL between the two tables would fight that. The service
	-- verifies a version before moving the pointer.
	published_version_id uuid,
	created_at timestamptz NOT NULL DEFAULT now(),
	updated_at timestamptz NOT NULL DEFAULT now(),
	UNIQUE (site_id, path),
	UNIQUE (id, site_id)
);

CREATE TABLE page_versions (
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
	site_id uuid NOT NULL,
	page_id uuid NOT NULL,
	title text NOT NULL CHECK (length(btrim(title)) > 0),
	seo jsonb NOT NULL DEFAULT '{}'::jsonb,
	blocks jsonb NOT NULL DEFAULT '[]'::jsonb,
	author_id uuid REFERENCES users (id) ON DELETE SET NULL,
	actor_kind text NOT NULL CHECK (actor_kind IN ('human', 'agent', 'mcp')),
	message text NOT NULL DEFAULT '',
	-- Non-null means the version has been a published anchor at least once.
	published_at timestamptz,
	created_at timestamptz NOT NULL DEFAULT now(),
	FOREIGN KEY (page_id, site_id) REFERENCES pages (id, site_id) ON DELETE CASCADE
);

CREATE INDEX page_versions_page_id_idx ON page_versions (page_id, created_at DESC);

CREATE TABLE page_drafts (
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
	site_id uuid NOT NULL,
	page_id uuid NOT NULL,
	author_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	-- The version this draft was started from, if any.
	base_version_id uuid REFERENCES page_versions (id) ON DELETE SET NULL,
	title text NOT NULL CHECK (length(btrim(title)) > 0),
	seo jsonb NOT NULL DEFAULT '{}'::jsonb,
	blocks jsonb NOT NULL DEFAULT '[]'::jsonb,
	-- Optimistic locking for autosave: one number per per-user draft.
	draft_version bigint NOT NULL DEFAULT 1,
	created_at timestamptz NOT NULL DEFAULT now(),
	updated_at timestamptz NOT NULL DEFAULT now(),
	FOREIGN KEY (page_id, site_id) REFERENCES pages (id, site_id) ON DELETE CASCADE,
	UNIQUE (page_id, author_id)
);

CREATE INDEX page_drafts_author_id_idx ON page_drafts (author_id);

ALTER TABLE pages ENABLE ROW LEVEL SECURITY;
ALTER TABLE pages FORCE ROW LEVEL SECURITY;
CREATE POLICY pages_scope ON pages
	USING (site_id = nullif(current_setting('app.site_id', true), '')::uuid);

ALTER TABLE page_versions ENABLE ROW LEVEL SECURITY;
ALTER TABLE page_versions FORCE ROW LEVEL SECURITY;
CREATE POLICY page_versions_scope ON page_versions
	USING (site_id = nullif(current_setting('app.site_id', true), '')::uuid);

ALTER TABLE page_drafts ENABLE ROW LEVEL SECURITY;
ALTER TABLE page_drafts FORCE ROW LEVEL SECURITY;
CREATE POLICY page_drafts_scope ON page_drafts
	USING (site_id = nullif(current_setting('app.site_id', true), '')::uuid);

-- +goose Down
-- The old shape is recreated empty: the Up migration deleted the old content.
DROP TABLE page_drafts;
DROP TABLE page_versions;
DROP TABLE pages;

CREATE TABLE pages (
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
	site_id uuid NOT NULL REFERENCES sites (id) ON DELETE CASCADE,
	path text NOT NULL CHECK (length(path) > 0 AND left(path, 1) = '/'),
	draft_revision_id uuid,
	published_revision_id uuid,
	created_at timestamptz NOT NULL DEFAULT now(),
	updated_at timestamptz NOT NULL DEFAULT now(),
	UNIQUE (site_id, path),
	UNIQUE (id, site_id)
);

CREATE TABLE page_revisions (
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
	site_id uuid NOT NULL,
	page_id uuid NOT NULL,
	title text NOT NULL CHECK (length(btrim(title)) > 0),
	seo jsonb NOT NULL DEFAULT '{}'::jsonb,
	blocks jsonb NOT NULL DEFAULT '[]'::jsonb,
	author_id uuid REFERENCES users (id) ON DELETE SET NULL,
	actor_kind text NOT NULL CHECK (actor_kind IN ('human', 'agent', 'mcp')),
	message text NOT NULL DEFAULT '',
	created_at timestamptz NOT NULL DEFAULT now(),
	FOREIGN KEY (page_id, site_id) REFERENCES pages (id, site_id) ON DELETE CASCADE
);

CREATE INDEX page_revisions_page_id_idx ON page_revisions (page_id, created_at DESC);

ALTER TABLE pages ENABLE ROW LEVEL SECURITY;
ALTER TABLE pages FORCE ROW LEVEL SECURITY;
CREATE POLICY pages_scope ON pages
	USING (site_id = nullif(current_setting('app.site_id', true), '')::uuid);

ALTER TABLE page_revisions ENABLE ROW LEVEL SECURITY;
ALTER TABLE page_revisions FORCE ROW LEVEL SECURITY;
CREATE POLICY page_revisions_scope ON page_revisions
	USING (site_id = nullif(current_setting('app.site_id', true), '')::uuid);
