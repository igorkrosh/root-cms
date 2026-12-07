-- name: CreatePage :one
INSERT INTO pages (id, site_id, path, template_id, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, site_id, path, status, template_id, created_by, published_version_id, created_at, updated_at;

-- name: UpdatePagePath :one
UPDATE pages
SET path = $2, updated_at = now()
WHERE id = $1 AND site_id = $3
RETURNING id, site_id, path, status, template_id, created_by, published_version_id, created_at, updated_at;

-- name: DeletePage :execrows
DELETE FROM pages WHERE id = $1 AND site_id = $2;

-- name: LockPage :one
SELECT id, site_id, path, status, template_id, created_by, published_version_id, created_at, updated_at
FROM pages
WHERE id = $1 AND site_id = $2
FOR UPDATE;

-- name: GetPage :one
SELECT p.id, p.site_id, p.path, p.status,
	COALESCE(pv.title, lv.title, p.path) AS title,
	p.template_id, COALESCE(t.name, '') AS template_name, t.current_version_id AS template_current_version_id,
	p.created_by, COALESCE(u.email, '') AS author_email,
	p.published_version_id, p.created_at, p.updated_at
FROM pages p
LEFT JOIN page_versions pv ON pv.id = p.published_version_id
LEFT JOIN LATERAL (
	SELECT title FROM page_versions
	WHERE page_id = p.id
	ORDER BY updated_at DESC, id
	LIMIT 1
) lv ON true
LEFT JOIN page_templates t ON t.id = p.template_id
LEFT JOIN users u ON u.id = p.created_by
WHERE p.id = $1 AND p.site_id = $2;

-- name: ListPages :many
SELECT p.id, p.site_id, p.path, p.status,
	COALESCE(pv.title, lv.title, p.path) AS title,
	p.template_id, COALESCE(t.name, '') AS template_name, t.current_version_id AS template_current_version_id,
	p.created_by, COALESCE(u.email, '') AS author_email,
	p.published_version_id, p.created_at, p.updated_at
FROM pages p
LEFT JOIN page_versions pv ON pv.id = p.published_version_id
LEFT JOIN LATERAL (
	SELECT title FROM page_versions
	WHERE page_id = p.id
	ORDER BY updated_at DESC, id
	LIMIT 1
) lv ON true
LEFT JOIN page_templates t ON t.id = p.template_id
LEFT JOIN users u ON u.id = p.created_by
WHERE p.site_id = $1
ORDER BY p.path
LIMIT $2 OFFSET $3;

-- name: CountPages :one
SELECT count(*) FROM pages WHERE site_id = $1;

-- name: InsertVersion :one
INSERT INTO page_versions (
	id, site_id, page_id, title, seo, blocks, orphan_blocks, layout,
	template_version_id, author_id, actor_kind, name, forked_from_version_id
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING id, site_id, page_id, title, seo, blocks, orphan_blocks, layout,
	template_version_id, author_id, actor_kind, name, forked_from_version_id,
	revision, created_at, updated_at;

-- name: GetVersion :one
SELECT v.id, v.site_id, v.page_id, v.title, v.seo, v.blocks, v.orphan_blocks,
	v.layout, v.template_version_id, v.author_id,
	COALESCE(u.email, '') AS author_email, v.actor_kind, v.name,
	v.forked_from_version_id, v.revision, v.created_at, v.updated_at
FROM page_versions v
LEFT JOIN users u ON u.id = v.author_id
WHERE v.id = $1 AND v.page_id = $2 AND v.site_id = $3;

-- name: ListVersions :many
SELECT v.id, v.site_id, v.page_id, v.title, v.seo, v.blocks, v.orphan_blocks,
	v.layout, v.template_version_id, v.author_id,
	COALESCE(u.email, '') AS author_email, v.actor_kind, v.name,
	v.forked_from_version_id, v.revision, v.created_at, v.updated_at
FROM page_versions v
LEFT JOIN users u ON u.id = v.author_id
WHERE v.page_id = $1 AND v.site_id = $2
ORDER BY v.updated_at DESC, v.id
LIMIT $3 OFFSET $4;

-- name: CountVersions :one
SELECT count(*) FROM page_versions WHERE page_id = $1 AND site_id = $2;

-- name: UpdateVersion :one
UPDATE page_versions
SET title = $4, seo = $5, blocks = $6, name = $7,
	revision = revision + 1, updated_at = now()
WHERE id = $1 AND page_id = $2 AND site_id = $3 AND revision = $8
RETURNING id, site_id, page_id, title, seo, blocks, orphan_blocks, layout,
	template_version_id, author_id, actor_kind, name, forked_from_version_id,
	revision, created_at, updated_at;

-- name: DeleteVersion :execrows
DELETE FROM page_versions WHERE id = $1 AND page_id = $2 AND site_id = $3;

-- name: SetPublishedVersion :one
UPDATE pages
SET published_version_id = $2, status = 'published', updated_at = now()
WHERE id = $1 AND site_id = $3
RETURNING id, site_id, path, status, template_id, created_by, published_version_id, created_at, updated_at;

-- name: HidePage :one
UPDATE pages
SET status = 'hidden', updated_at = now()
WHERE id = $1 AND site_id = $2
RETURNING id, site_id, path, status, template_id, created_by, published_version_id, created_at, updated_at;

-- name: GetPublishedPage :one
SELECT p.id AS page_id, p.site_id, p.path, v.id AS version_id, v.title, v.seo,
	v.blocks, v.layout, v.template_version_id
FROM pages p
JOIN page_versions v ON v.id = p.published_version_id
WHERE p.site_id = $1 AND p.path = $2 AND p.status = 'published';
