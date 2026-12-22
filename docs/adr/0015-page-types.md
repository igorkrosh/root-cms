# 0015 — Page types: site-scoped layout and text variables

- Status: accepted
- Date: 2026-12-09
- Supersedes: [0013](0013-page-templates.md)
- Superseded in part by: [0016](0016-page-type-versions.md) (the "Types are
  not versioned" decision) and [0019](0019-site-themes.md) (the global layout
  list)

## Context

Sites repeat the same page shape: a news article has a lead and a body, a
landing page has its own fields. The template model of ADR 0013 answered this
with pinned template versions, immutable slots and a roll-out job. That is more
mechanism than the first pass needs, and none of it shipped: the panel stores no
blocks, and the public renderer was a placeholder.

What the editor needs now is a small contract: a named page type that says which
code layout renders its pages and which text fields an editor fills.

## Decision

- **A page type is site-scoped data.** It stores a name, a code layout name and
  an ordered list of text variables `{key, label}`. It stores no markup and no
  component code; nothing from the database is compiled or interpreted.
- **Only text variables for now.** `key` is unique within the type and matches
  `^[a-z][a-z0-9_]*$`; `label` is what the editor sees. A richer field kind is a
  later pass and a new ADR if it changes the storage.
- **A page pins one type; a version holds the values.** `pages.type_id` is a
  nullable reference, so free-form pages keep working. The type is chosen in the
  page editor from the site's types and can change; values live in
  `page_versions.variables` as a map keyed by variable key.
- **Saving validates against the type.** Only declared keys are accepted; the
  missing ones become empty strings; an unknown key is `422`. Changing the type
  does not rewrite versions, so values of keys the new type does not declare
  stay stored but are not edited or rendered; switching back shows them until
  the next save.
- **Types are not versioned.** Editing a type changes the field list for every
  page of that type at once. Removing a field leaves the old values in the
  version until its next save. This is enough while the model is small; ADR
  0013's versioned structures remain the alternative if the field list must
  evolve without touching existing pages.
- **Delete is guarded.** A type any page pins cannot be deleted
  (`409 type_in_use`), so the reference never dangles.
- **A separate permission guards the structure.** `types:manage` creates,
  edits and deletes types and is granted to the admin role; `content:write`
  chooses a type and fills its values. Members read types.
- **The layout is a Laravel view.** The type's `layout` is a name from
  `GET /api/v1/layouts`; the renderer passes the title, SEO and ordered
  variables to that view and falls back to `base`. Every top-level
  `layouts/*.html` view is offered, a `_` file name makes it a hidden partial,
  and an optional `{{/* title: … */}}` comment names it in the panel. The view
  escapes every value through `html/template`.

## Consequences

- The mechanism fits in one table, one page reference and one JSONB column, and
  both faces (panel and agent API) share the handlers.
- Without template versions there is no per-page pin and no roll-out job;
  changing a type's field list is immediate for every page of that type.
- Blocks, rich text, media and slot-level structure remain unimplemented.

## Alternatives

- **Pinned template versions with slots and roll-out (ADR 0013).** Not rejected
  on merit, but it is a larger mechanism than the first content pass needs and
  none of it is implemented.
- **Types as code.** Rejected: a partner site must be able to define its own
  fields through the API, and the admin panel may do nothing the API cannot.
- **Store values on the page instead of the version.** Rejected: it would break
  explicit publishing and the fork/rollback semantics of versions.
