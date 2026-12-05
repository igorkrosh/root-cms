-- name: InsertPattern :one
INSERT INTO patterns (id, site_id, name, created_by)
VALUES ($1, $2, $3, $4)
RETURNING id, site_id, name, current_version_id, created_by, created_at, updated_at;

-- name: UpdatePattern :one
UPDATE patterns
SET name = $2, current_version_id = $3, updated_at = now()
WHERE id = $1 AND site_id = $4
RETURNING id, site_id, name, current_version_id, created_by, created_at, updated_at;

-- name: GetPattern :one
SELECT id, site_id, name, current_version_id, created_by, created_at, updated_at
FROM patterns
WHERE id = $1 AND site_id = $2;

-- name: ListPatterns :many
SELECT id, site_id, name, current_version_id, updated_at
FROM patterns
WHERE site_id = $1
ORDER BY name, id
LIMIT $2 OFFSET $3;

-- name: CountPatterns :one
SELECT count(*) FROM patterns WHERE site_id = $1;

-- name: DeletePattern :execrows
DELETE FROM patterns WHERE id = $1 AND site_id = $2;

-- name: InsertPatternVersion :one
INSERT INTO pattern_versions (id, site_id, pattern_id, blocks, created_by, actor_kind)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, site_id, pattern_id, blocks, created_by, actor_kind, created_at;

-- name: GetPatternVersion :one
SELECT id, site_id, pattern_id, blocks, created_by, actor_kind, created_at
FROM pattern_versions
WHERE id = $1 AND site_id = $2;

-- name: GetPatternVersionForPattern :one
SELECT id, site_id, pattern_id, blocks, created_by, actor_kind, created_at
FROM pattern_versions
WHERE id = $1 AND pattern_id = $2 AND site_id = $3;

-- name: ListPatternVersionBlocks :many
SELECT id, blocks FROM pattern_versions
WHERE site_id = $1 AND id = ANY($2::uuid[]);

-- name: CountPageVersionsUsingPattern :one
SELECT count(*)
FROM page_versions
WHERE site_id = $1 AND blocks @> $2::jsonb;

-- name: ListPageVersionIDsUsingPattern :many
SELECT id
FROM page_versions
WHERE site_id = $1 AND blocks @> $2::jsonb
ORDER BY id;

-- name: ListPageVersionsUsingPattern :many
SELECT v.id AS version_id, v.page_id, p.path, p.status AS page_status,
	v.name AS version_name, v.revision
FROM page_versions v
JOIN pages p ON p.id = v.page_id
WHERE v.site_id = $1 AND v.blocks @> $2::jsonb
ORDER BY p.path, v.updated_at DESC, v.id
LIMIT $3 OFFSET $4;

-- name: GetPageVersionBlocks :many
SELECT id, blocks, revision FROM page_versions
WHERE site_id = $1 AND id = ANY($2::uuid[]);

-- name: UpdatePageVersionBlocks :execrows
UPDATE page_versions
SET blocks = $3, revision = revision + 1, updated_at = now()
WHERE id = $1 AND site_id = $2 AND revision = $4;

-- name: InsertPatternRollout :one
INSERT INTO pattern_rollouts (
	id, site_id, pattern_id, version_id, total, created_by
) VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, site_id, pattern_id, version_id, status, total, processed,
	skipped, failed, error, created_by, created_at, updated_at;

-- name: GetPatternRollout :one
SELECT id, site_id, pattern_id, version_id, status, total, processed,
	skipped, failed, error, created_by, created_at, updated_at
FROM pattern_rollouts
WHERE id = $1 AND pattern_id = $2 AND site_id = $3;

-- name: StartPatternRollout :exec
UPDATE pattern_rollouts
SET status = 'running', total = $3, processed = 0, skipped = 0, failed = 0,
	error = '', updated_at = now()
WHERE id = $1 AND site_id = $2
  AND status IN ('queued', 'running', 'failed');

-- name: UpdatePatternRolloutProgress :exec
UPDATE pattern_rollouts
SET processed = $3, skipped = $4, failed = $5, updated_at = now()
WHERE id = $1 AND site_id = $2;

-- name: FinishPatternRollout :exec
UPDATE pattern_rollouts
SET status = $3, processed = $4, skipped = $5, failed = $6, error = $7,
	updated_at = now()
WHERE id = $1 AND site_id = $2;
