-- +goose Up
-- Patterns are replaced by page templates. Pattern blocks in existing page
-- versions are dropped: their content is not migrated. The database only held
-- test content, so the tables are removed outright.
UPDATE page_versions
SET blocks = COALESCE((
		SELECT jsonb_agg(block)
		FROM jsonb_array_elements(blocks) AS block
		WHERE block->>'type' <> 'pattern'
	), '[]'::jsonb),
	revision = revision + 1,
	updated_at = now()
WHERE blocks @> '[{"type":"pattern"}]'::jsonb;

DROP TABLE pattern_rollouts;
DROP TABLE pattern_versions;
DROP TABLE patterns;

-- +goose Down
-- Recreate the pattern schema empty; the Up migration deleted the data.
CREATE TABLE patterns (
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
	site_id uuid NOT NULL REFERENCES sites (id) ON DELETE CASCADE,
	name text NOT NULL CHECK (length(btrim(name)) > 0),
	current_version_id uuid,
	created_by uuid REFERENCES users (id) ON DELETE SET NULL,
	created_at timestamptz NOT NULL DEFAULT now(),
	updated_at timestamptz NOT NULL DEFAULT now(),
	UNIQUE (site_id, name),
	UNIQUE (id, site_id)
);

CREATE TABLE pattern_versions (
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
	site_id uuid NOT NULL,
	pattern_id uuid NOT NULL,
	blocks jsonb NOT NULL DEFAULT '[]'::jsonb,
	created_by uuid REFERENCES users (id) ON DELETE SET NULL,
	actor_kind text NOT NULL CHECK (actor_kind IN ('human', 'agent', 'mcp')),
	created_at timestamptz NOT NULL DEFAULT now(),
	FOREIGN KEY (pattern_id, site_id) REFERENCES patterns (id, site_id) ON DELETE CASCADE
);

CREATE INDEX pattern_versions_pattern_id_idx
	ON pattern_versions (pattern_id, created_at DESC, id);

CREATE TABLE pattern_rollouts (
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
	site_id uuid NOT NULL,
	pattern_id uuid NOT NULL,
	version_id uuid NOT NULL REFERENCES pattern_versions (id) ON DELETE CASCADE,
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
	FOREIGN KEY (pattern_id, site_id) REFERENCES patterns (id, site_id) ON DELETE CASCADE
);

CREATE INDEX pattern_rollouts_pattern_id_idx
	ON pattern_rollouts (pattern_id, created_at DESC);
CREATE UNIQUE INDEX pattern_rollouts_one_active_idx
	ON pattern_rollouts (pattern_id) WHERE status IN ('queued', 'running');

ALTER TABLE patterns ENABLE ROW LEVEL SECURITY;
ALTER TABLE patterns FORCE ROW LEVEL SECURITY;
CREATE POLICY patterns_scope ON patterns
	USING (site_id = nullif(current_setting('app.site_id', true), '')::uuid);

ALTER TABLE pattern_versions ENABLE ROW LEVEL SECURITY;
ALTER TABLE pattern_versions FORCE ROW LEVEL SECURITY;
CREATE POLICY pattern_versions_scope ON pattern_versions
	USING (site_id = nullif(current_setting('app.site_id', true), '')::uuid);

ALTER TABLE pattern_rollouts ENABLE ROW LEVEL SECURITY;
ALTER TABLE pattern_rollouts FORCE ROW LEVEL SECURITY;
CREATE POLICY pattern_rollouts_scope ON pattern_rollouts
	USING (site_id = nullif(current_setting('app.site_id', true), '')::uuid);
