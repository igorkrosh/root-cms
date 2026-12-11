# 0013 — Page templates: fixed structure, page-owned content, explicit roll-out

- Status: superseded by [0015](0015-page-types.md)
- Date: 2026-12-07
- Supersedes: [0012](0012-pinned-pattern-versions.md)

## Context

Sites repeat the same page shape: every news article has a lead, a body and a
CTA; every landing page has the same sections. Patterns (ADR 0012) made the
blocks reusable, but they carried content too: a page could only include a
pattern as an opaque block, not fill it with its own copy. What was missing was a
structure contract: a named page type whose block order is fixed while the
content belongs to each page.

The structure must stay editable over time, changes must not silently rewrite
live pages, and removing a section must not destroy the copy editors already
wrote.

## Decision

- **A page template is data, not code.** It stores a name, a code layout name
  and an ordered list of slots: `{slot_id, type, label}`. It never stores props
  or markup. Component types still come from the compile-time theme registry;
  layouts come from `theme/layouts/`.
- **Template versions are immutable.** Saving a template appends a version and
  moves `current_version_id`; it never rewrites a version.
- **A page pins a template version.** `pages.template_id` is fixed at creation;
  each version stores `template_version_id` and the resolved `layout`. A
  free-form page has neither, so existing pages and pages without a template
  keep working.
- **Version history is explicit.** Every version has an optional name and an
  author. `GET .../versions` lists immutable versions with `is_current`,
  `slot_count` and `pinned_page_version_count`; the editor compares them by
  `slot_id`. `PUT .../current-version` moves the current pointer to an older
  version — the rollback path — without touching pages; only a roll-out changes
  them.
- **The page owns the content.** Creating a page from a template instantiates
  every slot from the component example, or validates the blocks the caller
  sent. Saving checks slots against the pinned version: every slot must be
  filled once with the expected type; the server returns the template order.
  Adding, removing, reordering or retyping is `422`.
- **Roll-out is explicit and background.** `POST .../templates/{templateID}/rollouts`
  with a `version_id` queues a River job that repins every version of every
  bound page and bumps its `revision`. Only one roll-out per template is active;
  a retry skips versions already on the target.
- **Removed slots keep their content.** A block whose slot disappears moves to
  `page_versions.orphan_blocks`, which is never rendered or editable. A later
  version that restores the slot with the same `slot_id` moves the content back.
  A type change keeps the old content under the old type and installs a fresh
  example for the new type.
- **Removed slots are discoverable.** `GET /templates/{id}` returns
  `removed_blocks` from the version history, so the editor can restore a slot
  with its original `slot_id`.
- **Delete is guarded.** A template bound to any page cannot be deleted
  (`409 template_in_use`), so the foreign key never dangles.
- **Layouts are code.** A version renders through the layout name it pinned; an
  unknown name falls back to `base` rather than breaking the page. Only `base`
  ships today; a second layout is a code change.

Patterns are removed entirely: the template model covers the use case and does
not mix structure with included content.

## Consequences

- A page version plus its pinned template version fully determine the visible
  structure, so preview and rollback stay exact.
- Roll-out rewrites content between the visible list and the inactive pool; it
  never drops copy. The pool can grow when slots are removed or retyped, but it
  is bounded by the number of slots a template ever had.
- The editor is simpler for templated pages: no add/remove/reorder controls,
  only the content forms. Free-form pages keep the full editor.
- A template roll-out changes every version of every bound page, including
  drafts; open editors get `409 version_conflict`.
- Changing a page's template is not supported; create a new page instead.
- No per-save history was added. Orphans live on the version, not in a separate
  history table.
- The roll-out updates every version of a page in batches; a concurrent save
  either wins the revision or is skipped and can be rolled out again.

## Alternatives

- **Keep patterns and add templates on top:** two overlapping concepts, two
  roll-out mechanisms and two mental models. Rejected.
- **Copy the structure into each page once, no binding:** simplest, but the
  structure drifts and a template edit cannot reach existing pages.
- **Live template include:** every page changes instantly; a version would no
  longer determine its own output, breaking exact preview and rollback.
- **Delete removed slots with the content:** simpler storage, but loses copy on
  a routine template edit. The inactive pool keeps the model reversible.
- **A separate slot table:** makes slot identity explicit, but the immutable
  version history already contains the slots and can answer `removed_blocks`.
