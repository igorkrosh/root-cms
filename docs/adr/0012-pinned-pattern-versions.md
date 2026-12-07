# 0012 — Patterns as pinned immutable versions with an explicit roll-out

- Status: superseded by 0013
- Date: 2026-12-05

## Context

Sites repeat the same set of blocks on many pages: every news article starts
with the same hero and intro, every landing page closes with the same CTA. The
first plan for "patterns" copied the blocks into each page. A copy is simple,
but updating the set means editing every page by hand, and the copy leaves no
link back to the source.

A live include (a block that resolves the current pattern on every render)
updates every page instantly, but the version no longer determines its own
output: preview and rollback would show the current pattern, and a pattern edit
would change public pages without an explicit action.

## Decision

- **Pattern versions are immutable.** `patterns` is identity and
  `current_version_id`; `pattern_versions` is an append-only snapshot. Saving a
  pattern inserts a version and moves the pointer; it never rewrites a version.
- **A page pins a version.** The reserved block
  `{"type":"pattern","props":{"pattern_id":"…","pattern_version_id":"…"}}`
  names both ids. The renderer expands the pinned version on one level. A page
  version plus its pinned pattern versions fully determine the output, so
  preview and rollback stay exact.
- **Patterns cannot nest.** A pattern's blocks may not contain `pattern`; this
  removes recursion, cycles and unbounded render cost.
- **Editing a pattern never changes a page.** An explicit roll-out repins
  references. `POST /patterns/{patternID}/rollouts` with a `version_id` queues a
  River job, stores its progress in `pattern_rollouts`, and returns `202`. The
  worker rewrites the pinned blocks in batches and bumps each page version's
  `revision`, so open editors get `409 version_conflict`.
- **One roll-out per pattern is active.** A partial unique index on
  `status IN ('queued','running')` refuses a second one.
- **Delete is guarded.** A pattern referenced by any page version cannot be
  deleted (`409 pattern_in_use`), so a pin cannot dangle.
- **The render cache key stays `version+revision`.** The pin lives in the
  version's blocks; no pattern revision is needed in the key.
- **No GIN index on `page_versions.blocks` yet.** The usage query is rare and
  runs a site-scoped sequential scan; the index would add write amplification to
  the autosave-free save path. Revisit with a side table if roll-outs grow.

## Consequences

- Preview, rollback and forks are exact: they see the pinned versions, not the
  current ones.
- A pattern edit is cheap; a roll-out is the explicit bulk write. It is rare,
  batched, and retries are idempotent because references already on the target
  version are skipped.
- Two editors can still race a roll-out; the loser gets `409` and reloads.
- Immutable versions grow with edits. That is tiny next to page versions and
  can be pruned later.
- A pattern cannot share a block with another pattern; depth is one by design.
- There is no per-site `defaults` field; a pattern is just its blocks.

## Alternatives

- **Copy-on-insert only:** no roll-out cost, but the set drifts and updating it
  is manual. Kept as the mental model for a single inserted pattern.
- **Live include:** instant updates, but a version is no longer a snapshot and
  public pages change without an explicit action.
- **Mutable pattern versions:** a pin would stop being meaningful after the
  next edit, so the same problem returns.
- **Versioned patterns without a pin:** roll-out would need to resolve
  "whatever is current", losing exact preview and rollback.
