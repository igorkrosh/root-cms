# 0007 — Content model: blocks, immutable revisions and explicit publishing

- Status: superseded by 0009
- Date: 2026-12-02

## Context

Pages are edited by people in the admin panel and by agents through the API. A
mistake must be recoverable, an agent must be able to compose a valid page
without reading the code, and nothing stored in the database may become an
execution path. Editing a page also has to stay fast and simple: a page is a
document, not a workflow engine.

## Decision

- **A page is an identity plus two pointers.** `pages` stores the site, the
  path, `draft_revision_id` and `published_revision_id`. The content itself
  lives in `page_revisions`.
- **Revisions are immutable full snapshots.** Every save inserts a revision with
  the title, SEO, the full block list and the author metadata; it never updates
  an existing row. The draft pointer moves to the new revision. Full snapshots
  avoid diff application bugs and make history exact; the cost is duplicated
  JSON, which is acceptable for page-sized documents.
- **Publishing and rollback move the published pointer.** Publishing the draft
  and rolling back to an older revision are the same operation with a different
  revision id. Nothing is copied; rollback is instant and the cache key, which
  includes the revision id, changes with it.
- **A page is an ordered list of typed blocks.** A block is
  `{"id", "type", "props"}`. `props` is data; it carries no markup unless the
  component explicitly allows it. The server fills missing block ids and
  rejects duplicates.
- **Components are code, and their props struct is the schema.** Each component
  is a Go package under `backend/theme/components/` with a `Props` struct and a
  `templ` template. `GET /api/v1/components` derives the JSON Schema from the
  struct, so the editor and an agent build forms and payloads from one source of
  truth. An unknown type is a `422`, never a silently dropped block.
- **Rich text is sanitized on write and again before it is rendered.** The
  allowlist comes from `bluemonday`; scripts, event handlers, inline styles and
  `javascript:` URLs do not survive. `templ.Raw` exists only in the rich text
  component and never receives unsanitized input.
- **Layouts are code.** All pages of a built-in theme share
  `theme/layouts/*.templ`, which owns `<head>`: title, meta description,
  canonical URL, the theme stylesheet and later scripts shipped with the theme.
  There is no template editing through the API.
- **No arbitrary HTML or JavaScript from the database.** Per-site styling,
  analytics ids and similar head additions are typed fields rendered by the
  layout, never raw snippets. This keeps multi-tenant isolation and the XSS
  boundary intact.
- **Drafts never render publicly.** The public renderer reads only the published
  pointer. A path without a published revision is a `404`. Draft preview through
  a signed link is planned and will not enter the public cache.

## Consequences

- History grows with every save. Unchanged saves can be skipped later; for now
  the editor saves only on an explicit button, not on every keystroke.
- The same JSON Schema drives the admin form, block validation and component
  discovery for agents. A new component needs code and a deploy, not a schema
  file.
- Publishing is immediate but there is no scheduled publishing. Adding it means
  a new pointer state or a job, not a change to revisions.
- Per-site theming and custom CSS are separate, later decisions; the renderer
  already reads a single built-in layout.

## Alternatives

- **Mutable page row with a history table:** one extra write, but every read has
  to reconstruct the published state, and history can drift from the row. The
  pointer model keeps one source of truth per state.
- **Diff-based revisions:** less storage, but applying and rolling back diffs is
  error-prone and unnecessary at page size.
- **Templates or HTML edited through the API:** rejected by the invariant that
  content is data, never code; it would also turn every site into an XSS and
  tenant-isolation risk.
- **Arbitrary per-site `<script>` in the head:** rejected for the same reason.
  Typed analytics fields cover the real use case without an execution path.
