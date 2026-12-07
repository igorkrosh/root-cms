-- name: InsertPageTemplate :one
INSERT INTO page_templates (id, site_id, name, created_by)
VALUES ($1, $2, $3, $4)
RETURNING id, site_id, name, current_version_id, created_by, created_at, updated_at;

-- name: UpdatePageTemplate :one
UPDATE page_templates
SET name = $2, current_version_id = $3, updated_at = now()
WHERE id = $1 AND site_id = $4
RETURNING id, site_id, name, current_version_id, created_by, created_at, updated_at;

-- name: GetPageTemplate :one
SELECT id, site_id, name, current_version_id, created_by, created_at, updated_at
FROM page_templates
WHERE id = $1 AND site_id = $2;

-- name: ListPageTemplates :many
SELECT t.id, t.site_id, t.name, t.current_version_id,
	COALESCE(v.layout, 'base')::text AS layout, t.updated_at
FROM page_templates t
LEFT JOIN page_template_versions v ON v.id = t.current_version_id
WHERE t.site_id = $1
ORDER BY t.name, t.id
LIMIT $2 OFFSET $3;

-- name: CountPageTemplates :one
SELECT count(*) FROM page_templates WHERE site_id = $1;

-- name: DeletePageTemplate :execrows
DELETE FROM page_templates WHERE id = $1 AND site_id = $2;

-- name: InsertPageTemplateVersion :one
INSERT INTO page_template_versions (
	id, site_id, template_id, name, layout, blocks, created_by, actor_kind
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, site_id, template_id, name, layout, blocks, created_by, actor_kind, created_at;

-- name: GetPageTemplateVersion :one
SELECT id, site_id, template_id, name, layout, blocks, created_by, actor_kind, created_at
FROM page_template_versions
WHERE id = $1 AND template_id = $2 AND site_id = $3;

-- name: GetPageTemplateVersionByID :one
SELECT id, site_id, template_id, name, layout, blocks, created_by, actor_kind, created_at
FROM page_template_versions
WHERE id = $1 AND site_id = $2;

-- name: ListPageTemplateVersions :many
SELECT v.id, v.name, v.layout, v.created_at, v.actor_kind, v.created_by,
	COALESCE(u.email, '') AS author_email,
	jsonb_array_length(v.blocks) AS slot_count,
	(v.id = t.current_version_id) AS is_current,
	(
		SELECT count(*)
		FROM page_versions pv
		WHERE pv.site_id = v.site_id AND pv.template_version_id = v.id
	) AS pinned_page_version_count
FROM page_template_versions v
JOIN page_templates t ON t.id = v.template_id AND t.site_id = v.site_id
LEFT JOIN users u ON u.id = v.created_by
WHERE v.template_id = $1 AND v.site_id = $2
ORDER BY v.created_at DESC, v.id
LIMIT $3 OFFSET $4;

-- name: CountPageTemplateVersions :one
SELECT count(*) FROM page_template_versions
WHERE template_id = $1 AND site_id = $2;

-- name: GetPageTemplateVersionDetail :one
SELECT v.id, v.site_id, v.template_id, v.name, v.layout, v.blocks,
	v.created_by, COALESCE(u.email, '') AS author_email, v.actor_kind,
	v.created_at
FROM page_template_versions v
LEFT JOIN users u ON u.id = v.created_by
WHERE v.id = $1 AND v.template_id = $2 AND v.site_id = $3;

-- name: SetPageTemplateCurrentVersion :one
UPDATE page_templates
SET current_version_id = $2, updated_at = now()
WHERE id = $1 AND site_id = $3
RETURNING id, site_id, name, current_version_id, created_by, created_at, updated_at;

-- name: ListRetiredPageTemplateBlocks :many
SELECT DISTINCT ON (block->>'slot_id')
	(block->>'slot_id')::text AS slot_id,
	(block->>'type')::text AS type,
	COALESCE(block->>'label', '')::text AS label
FROM page_template_versions v
CROSS JOIN LATERAL jsonb_array_elements(v.blocks) AS block
WHERE v.template_id = $1 AND v.site_id = $2
  AND COALESCE(block->>'slot_id', '') <> ''
ORDER BY block->>'slot_id', v.created_at DESC;

-- name: ListPageTemplateUsages :many
SELECT p.id AS page_id, p.path, p.status AS page_status,
	(
		SELECT count(*)
		FROM page_versions v
		WHERE v.page_id = p.id AND v.site_id = p.site_id
	) AS version_count,
	p.updated_at
FROM pages p
WHERE p.site_id = $1 AND p.template_id = $2
ORDER BY p.path, p.id
LIMIT $3 OFFSET $4;

-- name: CountPageTemplateUsages :one
SELECT count(*) FROM pages WHERE site_id = $1 AND template_id = $2;

-- name: CountPageTemplateVersionUsages :one
SELECT count(*)
FROM page_versions v
JOIN pages p ON p.id = v.page_id AND p.site_id = v.site_id
WHERE p.site_id = $1 AND p.template_id = $2;

-- name: InsertPageTemplateRollout :one
INSERT INTO page_template_rollouts (
	id, site_id, template_id, version_id, total, created_by
) VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, site_id, template_id, version_id, status, total, processed,
	skipped, failed, error, created_by, created_at, updated_at;

-- name: GetPageTemplateRollout :one
SELECT id, site_id, template_id, version_id, status, total, processed,
	skipped, failed, error, created_by, created_at, updated_at
FROM page_template_rollouts
WHERE id = $1 AND template_id = $2 AND site_id = $3;

-- name: StartPageTemplateRollout :exec
UPDATE page_template_rollouts
SET status = 'running', total = $3, processed = 0, skipped = 0, failed = 0,
	error = '', updated_at = now()
WHERE id = $1 AND site_id = $2
  AND status IN ('queued', 'running', 'failed');

-- name: UpdatePageTemplateRolloutProgress :exec
UPDATE page_template_rollouts
SET processed = $3, skipped = $4, failed = $5, updated_at = now()
WHERE id = $1 AND site_id = $2;

-- name: FinishPageTemplateRollout :exec
UPDATE page_template_rollouts
SET status = $3, processed = $4, skipped = $5, failed = $6, error = $7,
	updated_at = now()
WHERE id = $1 AND site_id = $2;

-- name: ListPageTemplateVersionIDs :many
SELECT v.id
FROM page_versions v
JOIN pages p ON p.id = v.page_id AND p.site_id = v.site_id
WHERE p.site_id = $1 AND p.template_id = $2
ORDER BY v.id;

-- name: GetPageVersionsForTemplateRollout :many
SELECT id, blocks, orphan_blocks, revision, template_version_id
FROM page_versions
WHERE site_id = $1 AND id = ANY($2::uuid[]);

-- name: UpdatePageVersionTemplateStructure :execrows
UPDATE page_versions
SET blocks = $3, orphan_blocks = $4, template_version_id = $5, layout = $6,
	revision = revision + 1, updated_at = now()
WHERE id = $1 AND site_id = $2 AND revision = $7;
