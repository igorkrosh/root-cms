-- name: CreatePage :one
INSERT INTO pages (id, site_id, path, created_by)
VALUES ($1, $2, $3, $4)
RETURNING id, site_id, path, created_by, published_version_id, created_at, updated_at;

-- name: UpdatePagePath :one
UPDATE pages
SET path = $2, updated_at = now()
WHERE id = $1 AND site_id = $3
RETURNING id, site_id, path, created_by, published_version_id, created_at, updated_at;

-- name: DeletePage :execrows
DELETE FROM pages WHERE id = $1 AND site_id = $2;

-- name: LockPage :one
SELECT id, site_id, path, created_by, published_version_id, created_at, updated_at
FROM pages
WHERE id = $1 AND site_id = $2
FOR UPDATE;

-- name: GetPage :one
SELECT p.id, p.site_id, p.path, p.created_by, COALESCE(u.email, '') AS author_email,
	p.published_version_id, p.created_at, p.updated_at
FROM pages p
LEFT JOIN users u ON u.id = p.created_by
WHERE p.id = $1 AND p.site_id = $2;

-- name: ListPages :many
SELECT p.id, p.site_id, p.path,
	COALESCE(d.title, v.title, p.path) AS title,
	p.created_by, COALESCE(u.email, '') AS author_email,
	p.published_version_id, p.created_at, p.updated_at
FROM pages p
LEFT JOIN page_drafts d ON d.page_id = p.id AND d.author_id = $2
LEFT JOIN page_versions v ON v.id = p.published_version_id
LEFT JOIN users u ON u.id = p.created_by
WHERE p.site_id = $1
ORDER BY p.path
LIMIT $3 OFFSET $4;

-- name: CountPages :one
SELECT count(*) FROM pages WHERE site_id = $1;

-- name: GetPageTitle :one
SELECT COALESCE(d.title, v.title, p.path) AS title
FROM pages p
LEFT JOIN page_drafts d ON d.page_id = p.id AND d.author_id = $2
LEFT JOIN page_versions v ON v.id = p.published_version_id
WHERE p.id = $1 AND p.site_id = $3;

-- name: GetDraft :one
SELECT id, site_id, page_id, author_id, base_version_id, title, seo, blocks,
	draft_version, created_at, updated_at
FROM page_drafts
WHERE page_id = $1 AND author_id = $2 AND site_id = $3;

-- name: GetDraftByID :one
SELECT id, site_id, page_id, author_id, base_version_id, title, seo, blocks,
	draft_version, created_at, updated_at
FROM page_drafts
WHERE id = $1 AND page_id = $2 AND site_id = $3;

-- name: InsertDraft :one
INSERT INTO page_drafts (
	id, site_id, page_id, author_id, base_version_id, title, seo, blocks
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (page_id, author_id) DO NOTHING
RETURNING id, site_id, page_id, author_id, base_version_id, title, seo, blocks,
	draft_version, created_at, updated_at;

-- name: UpdateDraft :one
UPDATE page_drafts
SET title = $4, seo = $5, blocks = $6, draft_version = draft_version + 1,
	updated_at = now()
WHERE page_id = $1 AND author_id = $2 AND site_id = $3 AND draft_version = $7
RETURNING id, site_id, page_id, author_id, base_version_id, title, seo, blocks,
	draft_version, created_at, updated_at;

-- name: ReplaceDraft :one
UPDATE page_drafts
SET title = $4, seo = $5, blocks = $6, base_version_id = $7,
	draft_version = draft_version + 1, updated_at = now()
WHERE page_id = $1 AND author_id = $2 AND site_id = $3 AND draft_version = $8
RETURNING id, site_id, page_id, author_id, base_version_id, title, seo, blocks,
	draft_version, created_at, updated_at;

-- name: DeleteDraft :execrows
DELETE FROM page_drafts WHERE page_id = $1 AND author_id = $2 AND site_id = $3;

-- name: InsertVersion :one
INSERT INTO page_versions (
	id, site_id, page_id, title, seo, blocks, author_id, actor_kind, message,
	published_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id, site_id, page_id, title, seo, blocks, author_id, actor_kind,
	message, published_at, created_at;

-- name: MarkVersionPublished :one
UPDATE page_versions
SET published_at = COALESCE(published_at, now())
WHERE id = $1 AND page_id = $2 AND site_id = $3
RETURNING id, site_id, page_id, title, seo, blocks, author_id, actor_kind,
	message, published_at, created_at;

-- name: GetVersion :one
SELECT id, site_id, page_id, title, seo, blocks, author_id, actor_kind,
	message, published_at, created_at
FROM page_versions
WHERE id = $1 AND page_id = $2 AND site_id = $3;

-- name: ListVersions :many
SELECT id, site_id, page_id, title, seo, blocks, author_id, actor_kind,
	message, published_at, created_at
FROM page_versions
WHERE page_id = $1 AND site_id = $2
ORDER BY created_at DESC, id
LIMIT $3 OFFSET $4;

-- name: CountVersions :one
SELECT count(*) FROM page_versions WHERE page_id = $1 AND site_id = $2;

-- name: DeleteVersion :execrows
DELETE FROM page_versions WHERE id = $1 AND page_id = $2 AND site_id = $3;

-- name: SetPublishedVersion :one
UPDATE pages
SET published_version_id = $2, updated_at = now()
WHERE id = $1 AND site_id = $3
RETURNING id, site_id, path, created_by, published_version_id, created_at, updated_at;

-- name: ClearPublishedVersion :one
UPDATE pages
SET published_version_id = NULL, updated_at = now()
WHERE id = $1 AND site_id = $2
RETURNING id, site_id, path, created_by, published_version_id, created_at, updated_at;

-- name: GetPublishedPage :one
SELECT p.id AS page_id, p.site_id, p.path, v.id AS version_id, v.title, v.seo, v.blocks
FROM pages p
JOIN page_versions v ON v.id = p.published_version_id
WHERE p.site_id = $1 AND p.path = $2;
