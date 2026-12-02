-- name: CreatePage :one
INSERT INTO pages (id, site_id, path)
VALUES ($1, $2, $3)
RETURNING id, site_id, path, draft_revision_id, published_revision_id, created_at, updated_at;

-- name: UpdatePagePath :one
UPDATE pages
SET path = $2, updated_at = now()
WHERE id = $1 AND site_id = $3
RETURNING id, site_id, path, draft_revision_id, published_revision_id, created_at, updated_at;

-- name: DeletePage :execrows
DELETE FROM pages WHERE id = $1 AND site_id = $2;

-- name: LockPage :one
SELECT id, site_id, path, draft_revision_id, published_revision_id, created_at, updated_at
FROM pages
WHERE id = $1 AND site_id = $2
FOR UPDATE;

-- name: GetPage :one
SELECT p.id, p.site_id, p.path, r.title, p.draft_revision_id,
	p.published_revision_id, first.author_id, COALESCE(u.email, '') AS author_email,
	p.created_at, p.updated_at
FROM pages p
JOIN page_revisions r ON r.id = p.draft_revision_id
JOIN LATERAL (
	SELECT pr.author_id
	FROM page_revisions pr
	WHERE pr.page_id = p.id
	ORDER BY pr.created_at, pr.id
	LIMIT 1
) first ON true
LEFT JOIN users u ON u.id = first.author_id
WHERE p.id = $1 AND p.site_id = $2;

-- name: ListPages :many
SELECT p.id, p.site_id, p.path, r.title, p.draft_revision_id,
	p.published_revision_id, first.author_id, COALESCE(u.email, '') AS author_email,
	p.created_at, p.updated_at
FROM pages p
JOIN page_revisions r ON r.id = p.draft_revision_id
JOIN LATERAL (
	SELECT pr.author_id
	FROM page_revisions pr
	WHERE pr.page_id = p.id
	ORDER BY pr.created_at, pr.id
	LIMIT 1
) first ON true
LEFT JOIN users u ON u.id = first.author_id
WHERE p.site_id = $1
ORDER BY p.path
LIMIT $2 OFFSET $3;

-- name: CountPages :one
SELECT count(*) FROM pages WHERE site_id = $1;

-- name: CreatePageRevision :one
INSERT INTO page_revisions (
	id, site_id, page_id, title, seo, blocks, author_id, actor_kind, message
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id, site_id, page_id, title, seo, blocks, author_id, actor_kind,
	message, created_at;

-- name: SetDraftRevision :one
UPDATE pages
SET draft_revision_id = $2, updated_at = now()
WHERE id = $1 AND site_id = $3
RETURNING id, site_id, path, draft_revision_id, published_revision_id, created_at, updated_at;

-- name: SetPublishedRevision :one
UPDATE pages
SET published_revision_id = $2, updated_at = now()
WHERE id = $1 AND site_id = $3
RETURNING id, site_id, path, draft_revision_id, published_revision_id, created_at, updated_at;

-- name: ListPageRevisions :many
SELECT id, site_id, page_id, title, seo, blocks, author_id, actor_kind,
	message, created_at
FROM page_revisions
WHERE site_id = $1 AND page_id = $2
ORDER BY created_at DESC, id
LIMIT $3 OFFSET $4;

-- name: CountPageRevisions :one
SELECT count(*) FROM page_revisions WHERE site_id = $1 AND page_id = $2;

-- name: GetPageRevision :one
SELECT id, site_id, page_id, title, seo, blocks, author_id, actor_kind,
	message, created_at
FROM page_revisions
WHERE id = $1 AND page_id = $2 AND site_id = $3;

-- name: GetPublishedPage :one
SELECT p.id AS page_id, p.site_id, p.path, r.id AS revision_id, r.title, r.seo, r.blocks
FROM pages p
JOIN page_revisions r ON r.id = p.published_revision_id
WHERE p.site_id = $1 AND p.path = $2;
