# 0016 — Versioned page types

- Status: accepted
- Date: 2026-12-11
- Supersedes: the "Types are not versioned" decision of
  [0015](0015-page-types.md)

## Context

ADR 0015 gave a page type one mutable layout and variable list. Editing it
changed every page of the type at once, and there was no way to prepare a new
field list, roll it out deliberately, or keep a page on an older structure. The
page model already answers the same problem with mutable, shared versions and an
explicit published pointer; the type is the missing half of that symmetry.

## Decision

- **A type has versions; its name does not.** `page_types` keeps the site, the
  unique name and `active_version_id`. `page_type_versions` stores a name, an
  optional comment, the layout and the ordered text variables, with a `revision`
  for optimistic locking. Renaming a type is not a version.
- **The active version is the default.** Pages resolve their layout and fields
  through `COALESCE(pages.type_version_id, page_types.active_version_id)`.
- **Editing the active version rolls out immediately.** This keeps the ADR 0015
  behaviour for the common case: saving the type editor changes every page that
  follows the active version.
- **A new version is explicit.** Creating one copies an existing version and
  changes nothing until it is rolled out or pinned. All versions are usable;
  there is no separate draft or published status.
- **Roll out names the version.** It becomes active for pages without a pin.
  Pages that pinned another version keep it. The force roll-out also clears every
  pin of the type, which is the only way to update all pages at once.
- **A page pins at most one version of its own type.** `pages.type_version_id`
  is null (follow active) or a version of `pages.type_id`; changing or clearing
  the type clears the pin. Values stay in `page_versions.variables` and are
  validated against the effective version.
- **Delete is guarded.** A version that is active or pinned by a page cannot be
  deleted (`409 version_in_use`). Deleting a type is still refused while a page
  uses it.
- **The same permissions apply.** `types:manage` creates, edits, rolls out and
  deletes versions; `content:write` chooses a version on a page and fills its
  values. RLS scopes the new table by `site_id`.

## Consequences

- The type editor gains a versions list: open, fork, roll out, force roll out and
  delete, plus a warning while editing the active version. Every version carries
  an optional name and comment, and a fork suggests a name from its source.
- The page editor gains a version selector next to the type; content fields come
  from the effective version. Page versions carry an optional comment next to
  their name.
- Changing the variable keys of a version leaves old values stored in page
  versions until the next save, exactly as ADR 0015 described.
- A type always has an active version: creating a type writes version 1 in the
  same transaction. The deferrable foreign key allows the type and its first
  version to reference each other.

## Alternatives

- **Copy the type structure into the page row.** Rejected: a type change would
  need a fan-out job and pages could silently diverge from the type.
- **Draft and published type versions.** Rejected for now: pages choose a
  version explicitly, so a status adds a second axis without a user need.
- **Version the name too.** Rejected: the name is the identity used to address a
  type; rolling back a field list should not rename it.
