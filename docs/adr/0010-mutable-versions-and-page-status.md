# 0010 — Mutable versions and page status

- Status: accepted
- Date: 2026-12-04
- Supersedes: 0009 (personal drafts and immutable versions)

## Context

The personal-draft plus immutable-version model made a page look like two
different things: a private draft nobody else sees and a snapshot that can never
change. Editors had to learn when a save becomes a version, why a conflict only
exists inside one user's draft, and why a version cannot be fixed after a typo.
The same content appeared in two places with different rules.

The product wants one editable object per version, one explicit choice of what
the page rolls out, and an understandable page lifecycle.

## Decision

- **Remove `page_drafts`.** Versions are shared by the site team and are the
  only editable content object.
- **A version is mutable.** It stores title, SEO, blocks, a name (`name`),
  the author, `actor_kind`, `forked_from_version_id` and a `revision`.
  `revision` is the optimistic lock: a save with a stale revision is
  `409 version_conflict` and never overwrites a newer save.
- **A page has a status:** `draft`, `published` or `hidden`.
  - `draft` is the base status of a new page and has no published version;
  - `published` rolls out one version at the public path;
  - `hidden` answers 404 publicly but keeps the published pointer, so showing
    the page again does not choose a version.
- **Publishing takes an explicit `version_id`.** It sets the pointer and the
  status to `published`; it is also the rollback path. Hiding keeps the pointer;
  showing publishes the pointer again.
- **Editing a version is always explicit about the version.** The API addresses
  `/pages/{pageID}/versions/{versionID}`; there is no implicit draft. The admin
  keeps the selected version in the URL (`?version=`).
- **Forking copies content into a new version.** `forked_from_version_id`
  records the source. There is no merge or rebase; a fork is the handoff.
- **There is no per-save history.** A version is overwritten in place. To keep
  a state, fork it before editing.
- **Editing the live version changes the public page immediately.** The admin
  shows a warning. Fork first to prepare changes off the live site.
- **Deleting a version is blocked only while the page selects it**, hidden or
  published. The current published version is protected; older versions are
  not special.
- **Preview targets a version only.** The signed token carries site, page and
  version.
- **Migration `0005` resets page storage.** `pages`, `page_versions` and
  `page_drafts` are dropped and the first two are recreated. No content is
  migrated; nothing in the database was considered valuable. Take a backup.
- **Root invariant 4 is updated:** versions are mutable, publishing is explicit
  and reversible through the pointer.

## Consequences

- One object to learn: a version. "Edit", "fork", "roll out" and "hide" cover
  the workflow.
- Two editors on the same version conflict through `revision`; the loser can
  reload or save local content as a new version.
- There is no undo inside a version. Keeping history is a manual decision and a
  fork.
- A page can be edited while live; the admin must warn, and later caches must be
  keyed by version id **and revision**, not by version id alone.
- Versions are no longer private. Attribution still records who created a
  version, but every member of the site can edit it.
- Deleting a page is still hard and cascades every version.

## Alternatives

- **Keep immutable versions and add "edit a snapshot".** Reintroduces the two
  kinds of content and still needs a mutable branch object.
- **Auto-fork on editing the live version.** Hides the choice and creates
  versions nobody asked for; an explicit fork and a warning are simpler.
- **Make `hidden` clear the published pointer.** Showing the page would then
  require choosing a version again, and editing a hidden page could accidentally
  change what was live.
- **Keep per-save revisions underneath mutable versions.** More storage and a
  history UI; the product asked for one mutable object, not an audit trail.
