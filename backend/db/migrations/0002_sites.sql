-- +goose Up
-- Sites are workspace metadata: they are not scoped by a site_id of their own.
-- Access is filtered by membership or site:manage in the queries that read
-- them. Content tables that follow are site-scoped and use FORCE ROW LEVEL
-- SECURITY.

CREATE TABLE sites (
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
	name text NOT NULL CHECK (length(btrim(name)) > 0),
	created_at timestamptz NOT NULL DEFAULT now(),
	updated_at timestamptz NOT NULL DEFAULT now()
);

-- Hosts are stored normalized (lowercase, no trailing dot, no port). The
-- primary key is what makes host resolution deterministic.
CREATE TABLE site_domains (
	host text PRIMARY KEY CHECK (host = lower(host) AND length(host) > 0),
	site_id uuid NOT NULL REFERENCES sites (id) ON DELETE CASCADE,
	created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX site_domains_site_id_idx ON site_domains (site_id);

CREATE TABLE memberships (
	site_id uuid NOT NULL REFERENCES sites (id) ON DELETE CASCADE,
	user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	created_at timestamptz NOT NULL DEFAULT now(),
	PRIMARY KEY (site_id, user_id)
);

CREATE INDEX memberships_user_id_idx ON memberships (user_id);

-- Public host resolution runs without a session: app.host lets the lookup see
-- exactly the row for the requested host. app.workspace is set only for
-- requests whose principal holds site:manage; members read the domains of
-- their own sites. Every other case matches nothing.
ALTER TABLE site_domains ENABLE ROW LEVEL SECURITY;
ALTER TABLE site_domains FORCE ROW LEVEL SECURITY;

CREATE POLICY site_domains_scope ON site_domains
	USING (
		site_id = nullif(current_setting('app.site_id', true), '')::uuid
		OR host = nullif(current_setting('app.host', true), '')
		OR current_setting('app.workspace', true) = 'on'
		OR site_id IN (
			SELECT m.site_id
			FROM memberships m
			WHERE m.user_id = nullif(current_setting('app.user_id', true), '')::uuid
		)
	);

ALTER TABLE memberships ENABLE ROW LEVEL SECURITY;
ALTER TABLE memberships FORCE ROW LEVEL SECURITY;

CREATE POLICY memberships_scope ON memberships
	USING (
		site_id = nullif(current_setting('app.site_id', true), '')::uuid
		OR user_id = nullif(current_setting('app.user_id', true), '')::uuid
		OR current_setting('app.workspace', true) = 'on'
	);

-- Every permission exists from the start; the admin role holds all of them.
-- Permissions are read on every request, so existing sessions pick them up.
INSERT INTO permissions (name) VALUES
	('site:manage'),
	('content:write'),
	('content:publish'),
	('media:manage'),
	('tokens:manage'),
	('users:manage')
ON CONFLICT (name) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
JOIN permissions p ON p.name IN (
	'site:manage',
	'content:write',
	'content:publish',
	'media:manage',
	'tokens:manage',
	'users:manage'
)
WHERE r.name = 'admin'
ON CONFLICT DO NOTHING;

-- +goose Down
DROP TABLE memberships;
DROP TABLE site_domains;
DROP TABLE sites;

DELETE FROM permissions WHERE name IN (
	'site:manage',
	'content:write',
	'content:publish',
	'media:manage',
	'tokens:manage',
	'users:manage'
);
