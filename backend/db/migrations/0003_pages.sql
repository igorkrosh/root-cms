-- +goose Up
-- Pages are site-scoped content. A page row owns the identity (path) and two
-- pointers; the content itself lives in immutable revisions. Publishing moves a
-- pointer, so history is exact and rollback is instant.

CREATE TABLE pages (
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
	site_id uuid NOT NULL REFERENCES sites (id) ON DELETE CASCADE,
	path text NOT NULL CHECK (length(path) > 0 AND left(path, 1) = '/'),
	-- No foreign key on the pointers: deleting a page cascades its revisions, and
	-- a cyclic ON DELETE SET NULL between the two tables would fight that. The
	-- service verifies that a revision belongs to the page before moving a
	-- pointer.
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
	-- The composite key keeps a revision in the same site as its page; the page
	-- side is guarded by pages (id, site_id).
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

-- +goose Down
DROP TABLE page_revisions;
DROP TABLE pages;
