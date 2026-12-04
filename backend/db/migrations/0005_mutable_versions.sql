-- +goose Up
-- Reset page storage for mutable, shared versions. Personal drafts are gone and
-- the old content is not migrated: nothing in the current database was
-- considered valuable. This migration therefore drops and recreates:
--   pages         — identity, status and the published pointer
--   page_versions — mutable content documents with a revision for locking
--
-- Take a database backup first anyway.

DROP TABLE IF EXISTS page_drafts;
DROP TABLE IF EXISTS page_versions;
DROP TABLE IF EXISTS pages;

CREATE TABLE pages (
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
	site_id uuid NOT NULL REFERENCES sites (id) ON DELETE CASCADE,
	path text NOT NULL CHECK (length(path) > 0 AND left(path, 1) = '/'),
	status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'hidden')),
	created_by uuid REFERENCES users (id) ON DELETE SET NULL,
	-- No foreign key: deleting a page cascades its versions, and a cyclic
	-- ON DELETE SET NULL between the two tables would fight that. The service
	-- verifies a version before moving the pointer.
	published_version_id uuid,
	created_at timestamptz NOT NULL DEFAULT now(),
	updated_at timestamptz NOT NULL DEFAULT now(),
	UNIQUE (site_id, path),
	UNIQUE (id, site_id),
	-- A page without a published version is a draft; hidden keeps its pointer so
	-- showing it again is instant.
	CHECK ((status = 'draft') = (published_version_id IS NULL))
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
	-- The version this one was copied from, for showing the fork lineage.
	forked_from_version_id uuid REFERENCES page_versions (id) ON DELETE SET NULL,
	-- Optimistic locking: a save with a stale revision is a conflict.
	revision bigint NOT NULL DEFAULT 1 CHECK (revision > 0),
	created_at timestamptz NOT NULL DEFAULT now(),
	updated_at timestamptz NOT NULL DEFAULT now(),
	FOREIGN KEY (page_id, site_id) REFERENCES pages (id, site_id) ON DELETE CASCADE
);

CREATE INDEX page_versions_page_id_idx ON page_versions (page_id, updated_at DESC, id);
CREATE INDEX page_versions_forked_from_idx ON page_versions (forked_from_version_id);

ALTER TABLE pages ENABLE ROW LEVEL SECURITY;
ALTER TABLE pages FORCE ROW LEVEL SECURITY;
CREATE POLICY pages_scope ON pages
	USING (site_id = nullif(current_setting('app.site_id', true), '')::uuid);

ALTER TABLE page_versions ENABLE ROW LEVEL SECURITY;
ALTER TABLE page_versions FORCE ROW LEVEL SECURITY;
CREATE POLICY page_versions_scope ON page_versions
	USING (site_id = nullif(current_setting('app.site_id', true), '')::uuid);

-- +goose Down
-- The previous shape is recreated empty: the Up migration deleted the drafts
-- and versions that existed before it.
DROP TABLE page_versions;
DROP TABLE pages;

CREATE TABLE pages (
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
	site_id uuid NOT NULL REFERENCES sites (id) ON DELETE CASCADE,
	path text NOT NULL CHECK (length(path) > 0 AND left(path, 1) = '/'),
	created_by uuid REFERENCES users (id) ON DELETE SET NULL,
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
	base_version_id uuid REFERENCES page_versions (id) ON DELETE SET NULL,
	title text NOT NULL CHECK (length(btrim(title)) > 0),
	seo jsonb NOT NULL DEFAULT '{}'::jsonb,
	blocks jsonb NOT NULL DEFAULT '[]'::jsonb,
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
