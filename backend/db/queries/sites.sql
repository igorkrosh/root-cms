-- name: CreateSite :one
INSERT INTO sites (id, name) VALUES ($1, $2)
RETURNING id, name, created_at, updated_at;

-- name: AddSiteDomain :exec
INSERT INTO site_domains (site_id, host) VALUES ($1, $2);

-- name: DeleteSiteDomain :execrows
DELETE FROM site_domains WHERE site_id = $1 AND host = $2;

-- name: ListSiteDomains :many
SELECT host
FROM site_domains
WHERE site_id = $1
ORDER BY created_at, host
LIMIT $2 OFFSET $3;

-- name: CountSiteDomains :one
SELECT count(*) FROM site_domains WHERE site_id = $1;

-- name: LockSiteDomains :many
SELECT host
FROM site_domains
WHERE site_id = $1
FOR UPDATE;

-- name: DeleteSite :execrows
DELETE FROM sites WHERE id = $1;

-- name: AddMembership :exec
INSERT INTO memberships (site_id, user_id) VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: GetSite :one
SELECT s.id, s.name, d.host
FROM sites s
JOIN LATERAL (
	SELECT host
	FROM site_domains d
	WHERE d.site_id = s.id
	ORDER BY d.created_at, d.host
	LIMIT 1
) d ON true
WHERE s.id = $1
	AND (
		current_setting('app.workspace', true) = 'on'
		OR EXISTS (
			SELECT 1
			FROM memberships m
			WHERE m.site_id = s.id
				AND m.user_id = nullif(current_setting('app.user_id', true), '')::uuid
		)
	);

-- name: RenameSite :one
UPDATE sites
SET name = $2, updated_at = now()
WHERE id = $1
	AND (
		current_setting('app.workspace', true) = 'on'
		OR EXISTS (
			SELECT 1
			FROM memberships m
			WHERE m.site_id = sites.id
				AND m.user_id = nullif(current_setting('app.user_id', true), '')::uuid
		)
	)
RETURNING id, name, (
	SELECT d.host
	FROM site_domains d
	WHERE d.site_id = sites.id
	ORDER BY d.created_at, d.host
	LIMIT 1
) AS host;

-- name: ListSites :many
SELECT s.id, s.name, d.host
FROM sites s
JOIN LATERAL (
	SELECT host
	FROM site_domains d
	WHERE d.site_id = s.id
	ORDER BY d.created_at, d.host
	LIMIT 1
) d ON true
ORDER BY s.name, s.id
LIMIT $1 OFFSET $2;

-- name: ListMemberSites :many
SELECT s.id, s.name, d.host
FROM sites s
JOIN memberships m ON m.site_id = s.id
JOIN LATERAL (
	SELECT host
	FROM site_domains d
	WHERE d.site_id = s.id
	ORDER BY d.created_at, d.host
	LIMIT 1
) d ON true
WHERE m.user_id = $1
ORDER BY s.name, s.id
LIMIT $2 OFFSET $3;

-- name: CountSites :one
SELECT count(*)
FROM sites s
JOIN site_domains d ON d.site_id = s.id;

-- name: CountMemberSites :one
SELECT count(*)
FROM sites s
JOIN memberships m ON m.site_id = s.id
JOIN site_domains d ON d.site_id = s.id
WHERE m.user_id = $1;

-- name: GetSiteByHost :one
SELECT s.id, s.name
FROM site_domains d
JOIN sites s ON s.id = d.site_id
WHERE d.host = $1;
