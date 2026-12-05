# Content model

How a page is stored, edited and published. The current decision is
[ADR 0010](adr/0010-mutable-versions-and-page-status.md); it supersedes the
personal-draft model of [ADR 0009](adr/0009-personal-drafts-and-versions.md).
The REST contract is [`api/openapi.yaml`](../api/openapi.yaml).

## A page

A page belongs to one site and has one public path. The path is absolute,
normalized to lowercase, without a trailing slash; it is unique within the site.
`/api`, `/assets`, `/_`, `/healthz`, `/sitemap.xml` and `/robots.txt` are
reserved. Locale and translated paths are not part of the model yet.

The page row is identity, status and the published pointer. The content lives in
versions.

```json
{
  "id": "827d79bc-…",
  "path": "/about",
  "title": "About",
  "status": "published",
  "published_version_id": "cbb7167e-…",
  "author": { "id": "ed3b2ca2-…", "email": "editor@example.com" },
  "created_at": "2026-12-03T10:00:00Z",
  "updated_at": "2026-12-03T10:05:00Z"
}
```

The API returns the page author (the creator). It is omitted when the user no
longer exists; the admin shows a dash. The title is the published version's
title, then the most recently updated version's title, then the path.

## Status

| Status | `published_version_id` | Public |
|---|---|---|
| `draft` — the base status of a new page | null | 404 |
| `published` | set | the selected version |
| `hidden` | set (kept) | 404 |

The database enforces `draft ⇔ published_version_id IS NULL`. Hiding keeps the
pointer, so showing the page again publishes the same version without choosing
it anew.

## Versions

A version is one mutable content document: title, SEO, the ordered block list,
a name (`name`), the author, `actor_kind`, `forked_from_version_id`, a
`revision` and timestamps.

- The title and content belong to the version; the path belongs to the page.
- `revision` is the optimistic lock. A save sends the revision it read; a stale
  revision is `409 version_conflict` and never overwrites a newer save. It is an
  internal concurrency token and the admin never displays it.
- Editing a version overwrites it in place. There is no per-save history.
- Forking copies the content into a new version and sets
  `forked_from_version_id`; the source is not changed. There is no merge or
  rebase.
- Versions are shared by every member of the site. They are not personal.
- Deleting a version is blocked while the page selects it, whether the page is
  published or hidden. Other versions can be deleted.

Editing the version the page rolls out changes the public page immediately. The
admin shows a warning; fork first to prepare changes off the live site.

## Publishing

| Action | Page status | Published pointer |
|---|---|---|
| Create | `draft` | null |
| Publish(version_id) | `published` | that version |
| Hide | `hidden` | kept |
| Show (publish the kept version) | `published` | unchanged |
| Rollback (publish an older version) | `published` | that version |
| Delete the selected version | refused | — |
| Delete the page | every version cascades | — |

Publishing always names the version; there is no implicit "publish the draft"
step. Publishing an older version is the rollback path.

## Blocks

A page is an ordered list of blocks:

```json
{
  "id": "b1",
  "type": "hero",
  "label": "Intro",
  "props": { "heading": "About us", "align": "center" }
}
```

- `id` is stable within the page; reordering uses it, never the index. The server
  generates a UUID when it is missing and rejects duplicates.
- `type` selects a component. Unknown types are rejected with `422` and a JSON
  Pointer, so an editor never silently loses a block.
- `label` is an optional editor-only name for the block (at most 100
  characters). It never reaches the rendered page; the component title remains
  the public name.
- `props` is component data. It is validated against the component's JSON
  Schema; every problem is returned in `problems`, not only the first one.

## Patterns

A pattern is a named, reusable composition of blocks. It belongs to one site
and owns immutable versions; a page pins a version instead of copying the
blocks:

```json
{"id": "b3", "type": "pattern", "props": {"pattern_id": "…", "pattern_version_id": "…"}}
```

- A pattern version is immutable. Saving a pattern appends a version and moves
  `current_version_id`; pages that already pin an older version are unchanged.
- A pattern cannot contain another pattern. The renderer expands exactly one
  level and a missing version is skipped like an unknown component.
- Roll-out is explicit and background: `POST
  /api/v1/sites/{siteID}/patterns/{patternID}/rollouts` with a `version_id`
  queues a River job that repins every page version referencing the pattern and
  bumps its `revision`. Progress is read from the same path with
  `/rollouts/{rolloutID}`. Only one roll-out per pattern may be active, and a
  retry skips references already on the target version.
- A pattern referenced by any page version cannot be deleted; the API answers
  `409 pattern_in_use`.
- `pattern` is a reserved block type and is not listed by component discovery.
  The pattern and version ids come from `GET /api/v1/sites/{siteID}/patterns`.

## Components

Components are Go packages under `backend/theme/components/`. Each has:

- `props.go` — the `Props` struct, which is the only source of truth for the
  schema, plus validation and normalization;
- `<name>.templ` — the markup;
- `definition.go` — the registration used by `theme/registry.go`;
- tests.

`GET /api/v1/components` returns the type, title, description, the JSON Schema
derived from the struct and a valid example. The admin editor builds its forms
from that response, and an agent can compose a page from it alone. A new
component is a code change and a deploy; there is no runtime template editing.

The built-in theme currently ships `hero` and `rich_text`.

## Rich text

`rich_text` stores HTML in `props.html`. It is sanitized on write with the
`bluemonday` allowlist and sanitized again before rendering:

- no `<script>`, event handler attributes or inline styles;
- no `javascript:` URLs;
- unknown markup is stripped, not rejected.

`templ.Raw` exists only in the rich text component; everything else is escaped
by `templ`.

## Layout, head and assets

All pages of the theme share `backend/theme/layouts/base.templ`. It owns the
document:

- `<title>` from `seo.title`, falling back to the version title;
- `<meta name="description">` from `seo.description`;
- `<link rel="canonical">` from the site's primary host and the page path;
- `<link rel="stylesheet" href="/assets/theme.css?v=<hash>">`, embedded in the
  binary;
- the site header with the site name and the rendered blocks.

Scripts and stylesheet changes ship with the theme. The database can never add an
arbitrary `<script>`, raw `<head>` or template. Per-site styling
(`sites.theme`, `sites.custom_css`) and typed analytics fields are later work.

## Public rendering

A request is resolved in order: `Host` → site (`site_domains`), path → page with
status `published`, blocks → components. An unknown host, an unpublished path, a
`draft` and a `hidden` page are all `404`; versions are never reachable by path.
The response carries the canonical URL and
`Cache-Control: public, max-age=0, must-revalidate`.

Rendered HTML is not cached yet. When caching lands, the key must include the
published version id **and its `revision`**, because a version is mutable;
publishing and editing switch keys without a purge.

## Permissions and tenancy

Reading a page requires membership in the site. Editing and creating versions
requires `content:write`; publishing, hiding and deleting versions require
`content:publish`. Every query runs in a transaction scoped to the site;
`pages` and `page_versions` are protected by RLS that matches nothing without
the scope.

## Example

```bash
# create a draft page with its first version
curl -b /tmp/cms.txt -H 'Content-Type: application/json' \
  -d '{"path":"/about","title":"About us"}' \
  https://admin.<domain>/api/v1/sites/$SITE_ID/pages

# the versions API returns newest first; save the version you are editing
curl -b /tmp/cms.txt -H 'Content-Type: application/json' \
  -d '{"title":"About us","seo":{},"blocks":[{"type":"hero","props":{"heading":"About us"}}],"revision":1}' \
  https://admin.<domain>/api/v1/sites/$SITE_ID/pages/$PAGE_ID/versions/$VERSION_ID

# fork it to prepare another variant
curl -b /tmp/cms.txt -H 'Content-Type: application/json' \
  -d '{"from_version_id":"'$VERSION_ID'","name":"Before launch"}' \
  https://admin.<domain>/api/v1/sites/$SITE_ID/pages/$PAGE_ID/versions

# roll out the version
curl -b /tmp/cms.txt -H 'Content-Type: application/json' \
  -d '{"version_id":"'$VERSION_ID'"}' \
  https://admin.<domain>/api/v1/sites/$SITE_ID/pages/$PAGE_ID/publish
```

## Preview

A version can be opened without publishing it.

```bash
curl -b /tmp/cms.txt -H 'Content-Type: application/json' \
  -d '{"version_id":"'$VERSION_ID'"}' \
  https://admin.<domain>/api/v1/sites/$SITE_ID/pages/$PAGE_ID/preview
# {"url":"https://site-a.localhost/_preview/<token>","path":"/_preview/<token>","expires_at":"..."}
```

- The link is a bearer token: anyone who has it can open the version until it
  expires (`PREVIEW_TTL`, 15 minutes by default).
- The preview is rendered on the real site host with the theme, but with
  `Cache-Control: no-store`, `X-Robots-Tag: noindex, nofollow`,
  `Referrer-Policy: no-referrer` and a robots meta tag. It is not in the sitemap
  and never enters the public cache.
- The admin disables Preview while there are unsaved changes.
- The admin opens previews in a new tab. A signed link is not an access-control
  list: revoking a membership does not revoke a link already handed out; only
  expiry or rotating `PREVIEW_SECRET` does.
- The decision is in [ADR 0008](adr/0008-draft-preview.md); the version-only
  target is part of [ADR 0010](adr/0010-mutable-versions-and-page-status.md).

## Not implemented yet

Patterns, media and images in props, locales, sitemap, robots and feeds,
rendered-page caching, and per-site theming. Idempotency keys and the audit log
arrive with the agent API.

## Migration note

Migration `0005` resets page storage: it drops `pages`, `page_versions` and
`page_drafts` and recreates `pages` and `page_versions` with mutable versions and
page status. Old content, drafts and versions are not copied. Take a database
backup before applying it.
