# Content model

How a page is stored, edited and published. The current decisions are
[ADR 0010](adr/0010-mutable-versions-and-page-status.md) for versions and
publishing, [ADR 0015](adr/0015-page-types.md) for page types and
[ADR 0016](adr/0016-page-type-versions.md) for versioned type structures;
0015 supersedes the page-template model of
[ADR 0013](adr/0013-page-templates.md). Together they supersede the
personal-draft model of [ADR 0009](adr/0009-personal-drafts-and-versions.md)
and the pattern model of [ADR 0012](adr/0012-pinned-pattern-versions.md).
The REST contract is [`api/openapi.yaml`](../api/openapi.yaml).

> **Experiment branch.** The admin panel stores page types and their text
> variables. Blocks, page-template versions and rich content are not
> implemented: the public renderer renders the type's layout with the title,
> SEO and variables. The **Blocks**, **Page templates** and related sections
> below describe
> the previous model on `main`; they are kept as the reference and are
> superseded by page types.

## A page

A page belongs to one site and has one public path. The path is absolute,
normalized to lowercase, without a trailing slash; it is unique within the site.
`/api`, `/assets`, `/_`, `/healthz`, `/sitemap.xml`, `/robots.txt` and
`/storage` are reserved. Locale and translated paths are not part of the model
yet.

The page row is identity, status and the published pointer. The content lives in
versions.

```json
{
  "id": "827d79bc-…",
  "path": "/about",
  "title": "About",
  "status": "published",
  "type_id": "5b4c…",
  "type_version_id": null,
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

A version is one mutable content document: title, SEO, the variables of
the page type (`variables`, a map keyed by variable key), a name (`name`), an
optional comment (`comment`), the author, `actor_kind`,
`forked_from_version_id`, a `revision` and timestamps.

- The title and content belong to the version; the path belongs to the page.
- `name` identifies the version for editors and `comment` records what changed;
  both are optional and shown in the editor and the version list.
- `revision` is the optimistic lock. A save sends the revision it read; a stale
  revision is `409 version_conflict` and never overwrites a newer save. It is an
  internal concurrency token and the admin never displays it.
- Editing a version overwrites it in place. There is no per-save history.
- Forking copies the content into a new version and sets
  `forked_from_version_id`; the source is not changed. The fork gets a default
  name and no comment. There is no merge or rebase.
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

## Page types

A page type is site-scoped data: a name, a code layout and an ordered list of
typed fields. It tells the editor which fields a page of that type fills and
which layout renders it. The name is the identity of the type; the layout and
the variables belong to its versions:

```json
{
  "id": "5b4c…",
  "name": "News",
  "active_version_id": "9a1e…",
  "layout": "base",
  "variables": [
    { "key": "lead", "label": "Lead", "type": "text", "default": "", "settings": null },
    { "key": "body", "label": "Body", "type": "text", "default": "", "settings": null },
    {
      "key": "price",
      "label": "Price",
      "type": "number",
      "default": "9.9",
      "settings": { "min": "0", "max": "1000", "step": "0.1" }
    },
    {
      "key": "cover",
      "label": "Cover",
      "type": "image",
      "default": "",
      "settings": null
    },
    {
      "key": "brochure",
      "label": "Brochure",
      "type": "file",
      "default": "",
      "settings": { "extensions": ["pdf", "docx"] }
    },
    {
      "key": "slider",
      "label": "Slider",
      "type": "array",
      "default": "",
      "settings": {
        "maxItems": 10,
        "fields": [
          { "key": "image", "label": "Image", "type": "image", "default": "", "settings": null },
          { "key": "title", "label": "Title", "type": "text", "default": "", "settings": null },
          { "key": "link", "label": "Link", "type": "text", "default": "", "settings": null }
        ]
      }
    }
  ]
}
```

- The type is data, not code: nothing in the database is compiled or
  interpreted. `layout` is one of the names
  `GET /api/v1/sites/{siteID}/layouts` returns for the site's theme; each name
  maps to a Laravel view under that theme's `layouts/` directory, and `key`
  names a variable that view reads.
- Every top-level `layouts/*.html` view is a layout. A file whose name starts
  with `_` is a partial: it is not offered and cannot be assigned. The first line
  may set the editor title with `{{/* title: Новость */}}`; without it the file
  name is title-cased (`news-article` becomes "News Article").
- `name` is unique within the site and is not versioned. `key` is unique within
  the version and matches `^[a-z][a-z0-9_]*$`; `label` is the editor-facing name.
  A version also carries an optional name and comment for editors.
- Every variable carries a `type`; `text`, `number`, `image`, `file` and
  `array` exist today and an omitted or empty value reads as `text`; an unknown
  kind is rejected with `422`. More kinds add their options to `settings`.
- A `number` variable is a decimal stored and returned as a string, never as a
  float. Its `settings` object holds optional inclusive `min` and `max` and a
  `step`; text variables' `settings` is null. The step is the allowed increment
  from zero: `0.1` accepts `1.2` and rejects `1.25`, and `1` means whole
  numbers. A number value must be a multiple of the step and inside the
  bounds; an invalid value answers `422` with the variable's key.
- An `image` variable is a file variable with fixed image types: it stores the
  id of one `files` row of the site that is an image, its `settings` is null and
  it has no default. The renderer turns the id into the file's public URL and
  passes the image's name as `alt`, falling back to the file's uuid when the
  name is empty. An id from another site or a non-image file is rejected with
  `422`.
- A `file` variable also stores the id of one `files` row of the site, has no
  default, and its `settings.extensions` lists the accepted lower-case
  extensions without dots. An empty list accepts any safe file; active content
  types (`html`, `js`, `svg`, `xml` and similar) can never be accepted. The
  renderer turns the id into the file's public URL and passes the name as the
  link text. A file outside the allowed extensions is rejected with `422`.
- An `array` variable stores an ordered list of objects. Its `settings` holds
  `maxItems` (an optional cap from 1 to 1000; 100 when omitted) and `fields`,
  an ordered list of element fields `{key, label, type, default, settings}`.
  Element fields may be `text`, `number`, `image` or `file`; nested arrays are
  rejected with `422`. Field keys are unique within the array and defaults work
  like top-level variables. A page version stores the list under the variable
  key; each item is an object keyed by field key, missing fields are filled
  from their defaults on save, unknown fields and values failing a field's
  rules are rejected with `422`. The renderer exposes `Items`, each with
  ordered `Fields`, turning nested file ids into public URLs and names.
- A top-level variable may carry a `group` name (an empty string means none).
  Variables of the same non-empty group must be adjacent in the ordered list;
  the panel shows them as one block and moves the whole block, while the
  variables inside keep their own order. Nested array fields cannot be grouped.
  Grouping is purely organizational: page values and rendering are unchanged.
- Text, number, image and file variables may carry a `default`; an empty string
  means none. A page version that has no value for the key renders the default,
  while an explicit empty value stays empty. Saving a version no longer fills
  the missing keys, so absence and emptiness are different states.
- Creating a type writes version 1, named `Initial version`, and makes it
  active. A version is one mutable structure with a name, an optional comment
  and a `revision`; a save sends the revision it read and a stale one is
  `409 version_conflict`, so two editors do not overwrite each other.
- Editing the active version in place rolls the change out immediately to every
  page that follows it. Creating a new version copies an existing one (and
  suggests a default name) and leaves every page as it is until that version is
  rolled out or pinned.
- Rolling out a version makes it active. Pages that pinned a version keep it;
  the explicit force roll-out (the `force` flag) switches every page of the type
  and clears its pin.
- A page pins one type through `pages.type_id` (null for a free-form page) and
  may pin one version through `pages.type_version_id` (null follows the active
  version). Changing or clearing the type clears the version pin.
- Every version is available to pin; there is no separate draft or published
  status. Deleting a version is refused while it is active or pinned by a page
  (`409 version_in_use`).
- Variable values belong to the page version, not to the type or the page.
  Saving a page version accepts only the keys the effective type version
  declares and answers `422` for a key it does not declare; a key it omits stays
  absent and renders the variable's default. Number values are decimal strings;
  text values are kept verbatim. Switching the type version hides stored values
  whose keys it does not declare; switching back shows them again until the
  next save.
- A type that any page pins cannot be deleted (`409 type_in_use`).
- Creating, editing, rolling out and deleting types and their versions requires
  `types:manage`, which the admin role holds. Choosing a type or version and
  filling its variables requires `content:write`.

The REST contract is in [`api/openapi.yaml`](../api/openapi.yaml). Public
rendering through the named layout is wired: the renderer reads the effective
type version (the page's pin or the type's active version), passes the title, SEO
and the ordered variables to that view and falls back to `base` for a page
without a type or an unknown name.

## Global variables

Global variables are site-wide typed values that are independent of page types:
a phone number, contacts or a social link can be filled once per site and read
by every layout.

- They live in `site_variables`, one row per site, with `variables` (the
  ordered definitions), `values` (the current values keyed by variable key) and
  a `revision`. The definitions use the same shape and validation as page-type
  variables: `key`, `label`, `type`, `default`, `group` and `settings`, with the
  same `text`, `number`, `image`, `file` and `array` kinds. Values are validated
  by the same code as page-version values; image and file ids must belong to the
  site and match the variable's kind and extensions.
- Values are live. Saving takes effect on every public page immediately; there
  are no versions, drafts or publishing steps. A stale `revision` answers
  `409 revision_conflict`. A save requires `content:write`; reading requires
  site membership.
- Every public layout receives the variables as `.Globals`, keyed by variable
  key and resolved like page variables: file ids become public URLs with their
  names as `alt` or link text, arrays expose ordered `Items` and `Fields`, and a
  missing value renders the variable's default. A key that is not declared
  renders as an empty value. Page variables stay in `.Variables`.
- Saving requires a value for every declared variable: non-empty text or
  number, a file for image/file and at least one item for an array.
- Deleting a variable drops its value; renaming its key does not rewrite
  layouts, so keys are stable identifiers referenced by template code.
- The panel edits definitions and current values on `/sites/{site}/variables`.
  The REST contract is `GET` and `PUT /api/v1/sites/{site}/variables` in
  [`api/openapi.yaml`](../api/openapi.yaml).

## Blocks

A page is an ordered list of blocks:

```json
{
  "id": "b1",
  "slot_id": "intro",
  "type": "hero",
  "label": "Intro",
  "props": { "heading": "About us", "align": "center" }
}
```

- `id` is stable within the page; reordering uses it, never the index. The server
  generates a UUID when it is missing and rejects duplicates.
- `slot_id` is present on a version pinned to a page template: it names the slot
  the block fills. It is absent on a free-form page.
- `type` selects a component. Unknown types are rejected with `422` and a JSON
  Pointer, so an editor never silently loses a block.
- `label` is an optional editor-only name for the block (at most 100
  characters). It never reaches the rendered page; the component title remains
  the public name.
- `props` is component data. It is validated against the component's JSON
  Schema; every problem is returned in `problems`, not only the first one.

## Page templates

A page template fixes the block structure of a page. It belongs to one site and
owns immutable versions; a page pins a version instead of copying the blocks:

```json
{
  "id": "5b4c…",
  "name": "News article",
  "version_name": "Before the redesign",
  "layout": "base",
  "current_version_id": "9a1e…",
  "blocks": [
    { "slot_id": "intro", "type": "hero", "label": "Intro" },
    { "slot_id": "body", "type": "rich_text", "label": "Body" }
  ],
  "removed_blocks": []
}
```

- A template version stores only the ordered slots: a stable `slot_id`, a
  component type and an optional label. It stores no `props`; content belongs to
  the page version.
- `layout` is the name of a code layout in `backend/theme/layouts/`; the
  database never stores markup. The theme currently ships `base`. `GET
  /api/v1/components` returns the available layouts (`name`, `title`), so the
  editor and an agent build the same list.
- A page is optionally created from a template: `POST .../pages` with
  `template_id`. The page row remembers the template (`pages.template_id`), its
  first version pins the template's current version, and every slot is
  instantiated with the component's example props. Omitting `blocks` uses the
  examples; sending `blocks` validates them against the structure.
- A page without a template is free-form and behaves as before.
- A bound page cannot change its template.
- Saving a bound version validates the slots against the **pinned** template
  version: every slot must be filled once with the expected type. The server
  ignores the order in the payload and returns the template order. Adding,
  removing or retyping a block is a `422`.
- A new blank version of a bound page starts from the template's current
  version. Forking copies the pin, the layout and the content.
- Each version carries an optional `name` (at most 500 characters), an
  editor-only label shown in the history. It is not content and is not rendered.
- `GET .../templates/{templateID}/versions` lists the immutable versions newest
  first with `is_current`, `slot_count` and `pinned_page_version_count`; `GET
  .../versions/{versionID}` returns the layout and slots of one version.
- `PUT .../templates/{templateID}/current-version` with a `version_id` moves
  `current_version_id` to another version. This is the template rollback path:
  new pages pin it, while existing pages keep their pin until an explicit
  roll-out. The admin compares versions by `slot_id` (layout, added, removed,
  moved, type and label changes).
- A page carries `template_current_version_id`; the editor marks the version it
  pins as `current` or `older than current`.
- Editing a template appends a version and moves `current_version_id`; pages keep
  their pin until an explicit roll-out.
- Roll-out is explicit and background: `POST
  /api/v1/sites/{siteID}/templates/{templateID}/rollouts` with a `version_id`
  queues a River job that repins every version of every bound page, lays the
  existing content over the new slots and bumps each `revision`. It returns
  `202`; progress is read from the same path with `/rollouts/{rolloutID}`. Only
  one roll-out per template may be active, and a retry skips versions already on
  the target.
- Roll-out never deletes content. A block whose slot disappears moves to the
  version's inactive pool (`page_versions.orphan_blocks`), which is never
  rendered or editable. A later template version that restores the slot with the
  same `slot_id` moves the content back. A type change keeps the old content in
  the pool under the old type and installs a fresh example for the new type.
  Restoring the old type brings the old content back.
- `GET .../templates/{templateID}` returns `removed_blocks`: slots from earlier
  versions that the current version no longer contains. The admin restores one
  with the same `slot_id`; the next roll-out returns its content.
- A template bound to any page cannot be deleted; the API answers `409
  template_in_use`.
- The REST contract for templates is in [`api/openapi.yaml`](../api/openapi.yaml).

### Moving pages to a new template version

1. Save a new template version. It is appended and becomes current.
2. `Set current` another version if new pages should pin it; this does not
   touch existing pages.
3. Open the template's `Versions` tab and use `Roll out` on the target version.
   The job repins every version of every page bound to the template and bumps
   each `revision`. It is global: there is no per-page roll-out.
4. Content survives: existing slots keep their props, removed slots go to the
   inactive pool, restored slots bring their content back, and new slots start
   from the component example. Published pages change immediately; open editors
   get a conflict.

The admin links from a page to the template's `Versions` tab and warns when the
version the page pins is older than the template's current version.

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

## Themes, layouts and assets

A theme is a code directory with `layouts/*.html` and `public/*` assets. The
built-in `default` theme lives in `backend/theme/default/`; client themes live
under `EXTENSIONS_DIR/themes/<name>/` and replace a built-in theme of the same
name. `support/themes` discovers them (a `_` layout file name is a hidden
partial, an optional `{{/* title: … */}}` comment localizes the panel name).
Every theme provides `layouts/base.html`.

A site stores `sites.theme` (default `default`, chosen in site settings). A
page version stores a layout name such as `base`, resolved within the site's
theme at render time, so switching themes never rewrites page types or versions.
If a layout is missing, the renderer uses the theme's `base`; if the theme is
unavailable, it uses the built-in `default`. The database never carries `<head>`
markup, scripts or arbitrary HTML.

`base` owns the document and references its theme assets through the hashed
`vendorAsset` helper under `/vendor/themes/<name>/`. It renders the title, meta
description, page variables and site-wide globals. Scripts and stylesheet
changes ship with the theme; per-site custom CSS and template editing are not
part of the model.

## Public rendering

A request is resolved in order: `Host` → site (`site_domains`), path → page with
status `published`, blocks → components. An unknown host, an unpublished path, a
`draft` and a `hidden` page are all `404`; versions are never reachable by path.
The renderer uses the layout of the effective type version (the page's pin or
the type's active version, or `base`) within the site's theme and renders the
title, SEO and text variables; the response carries
`Cache-Control: public, max-age=0, must-revalidate`.

Rendered HTML is not cached yet. When caching lands, the key must include the
published version id **and its `revision`**, because a version is mutable;
publishing and editing switch keys without a purge.

## Permissions and tenancy

Reading a page requires membership in the site. Editing and creating versions
requires `content:write`; publishing, hiding and deleting versions require
`content:publish`; creating, editing, rolling out and deleting page types and
their versions require `types:manage`, which the admin role holds. Every query
runs in a transaction scoped to the site; `pages`, `page_versions`,
`page_types` and `page_type_versions` are protected by RLS that matches nothing
without the scope.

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

## Files

A file is uploaded once to a site and stored as a `files` row; an image is a
file with an image content type. The file lives on the public disk at
`storage/app/public/files/<site>/<uuid>.<ext>` and is served at
`/storage/files/…` on every host; the row and its queries are scoped to the
site by RLS. `POST /api/v1/sites/{site}/files` takes the file and an optional
name; `PATCH …/files/{id}` renames it. The admin panel uploads through the same
endpoints.

- Any safe file up to 8 MiB is accepted; active content that could execute on a
  site host (HTML, XHTML, JavaScript, XML) is rejected with `422`. A file's
  type is detected from its bytes, never from the request header.
- Images are JPEG, PNG, GIF, BMP, WebP and SVG. SVG is accepted only in a small
  drawing subset: no `<script>`, `<foreignObject>`, styles, event-handler
  attributes or external references. Anything else is rejected with `422`
  rather than stored.
- `name` is the editor-facing link or alt text; when empty, the layout renders
  the file's uuid. The name can be changed after upload.
- A page version stores the file id, not the URL. Replacing or removing the
  file in a page version leaves the old file on the disk; cleaning up
  unreferenced files is a later pass, and a draft's file is reachable by its
  unguessable UUID URL.

## Not implemented yet

Locales, sitemap, robots and feeds, rendered-page caching, and per-site theming.
Idempotency keys and the audit log arrive with the agent API.

## Migration note

Migration `0008` removes pattern blocks from page versions and drops the pattern
tables. Migration `0009` adds page templates and the columns a bound page needs:
`pages.template_id`, `page_versions.template_version_id`,
`page_versions.layout` and `page_versions.orphan_blocks`. Migration `0010` makes
the template references deferrable, so deleting a site cascades its pages and
templates in one statement without depending on constraint order. Migration
`0011` adds the optional template version name. The database
held test content; old pattern blocks are not migrated. Take a database backup
before applying it.
