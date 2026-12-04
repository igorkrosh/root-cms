# 0009 — Personal drafts and explicit versions

- Status: superseded by 0010
- Date: 2026-12-03
- Supersedes: 0007 (the revision-per-save model)

## Context

ADR 0007 made every save an immutable revision. In practice that produced dozens
of rows per editing session, most of them meaningless, and the history became
noise. It also made a shared draft a conflict magnet: two editors overwrote each
other, and a conflict could only be resolved by touching somebody else's draft.

The product needs autosave, a clean history, and independent work by people and
agents on the same page.

## Decision

- **Every page has personal drafts, not one shared draft.** A draft belongs to
  one user and one page, with `UNIQUE (page_id, author_id)`. It is mutable and
  includes an optimistic-locking counter (`draft_version`). A user never sees or
  edits another user's draft.
- **Autosave writes the personal draft.** It never creates a version. A stale
  `draft_version` is a `409 draft_conflict`; the client stops autosaving and
  offers Reload or "Save my version and continue".
- **A version is an immutable snapshot.** Versions are created only:
  - explicitly from a draft;
  - by publishing the draft;
  - by resolving a same-user conflict (the server draft and the local content
    are both snapshotted before the draft is replaced).
- **A version records `published_at` once it becomes an anchor.** The page keeps
  `published_version_id`. Publishing an unchanged draft reuses the current
  published version instead of creating a duplicate.
- **Publishing a version moves the pointer.** Publishing a draft snapshots it
  first. Unpublishing clears the pointer; drafts and versions stay.
- **Version deletion:** the current published version cannot be deleted. A
  version that was published before requires explicit confirmation; a version
  that was never published can be deleted normally. Deleting a version breaks
  preview links to it.
- **Conflicts are only within one user's draft** (two tabs or two agents on the
  same account). Different users do not conflict; they work in different drafts.
  Collaboration happens by creating or publishing a version and starting a draft
  from it.
- **The first draft is created with the page for its creator.** Another user's
  first visit starts from the published version (or the latest version); it never
  copies somebody else's draft.
- **The old tables are dropped and recreated.** The revision-per-save rows had no
  value, so migration `0004` resets `pages` and replaces `page_revisions` with
  `page_drafts` and `page_versions`. Data is not copied; take a backup first.
- **Preview tokens target a draft or a version**, not a revision.

## Consequences

- Autosave is cheap and history is meaningful. A version exists because someone
  decided it should.
- There is no real-time co-editing and no merge. Two people working on one page
  have independent drafts; moving work between them is an explicit version.
- Last publish wins. The editor should warn when the draft is based on an older
  published version.
- Deleting a version is destructive for links and anchors; the current published
  one is protected.
- The old `revision` vocabulary disappears from new code and UI; it remains in
  git history and old migration files.

## Alternatives

- **Keep immutable revisions and prune draft noise:** still writes rows for every
  save and deletion breaks preview links. Rejected.
- **One shared draft plus branches:** supports collaboration but needs draft
  selection, ownership and merge semantics. More UI and more edge cases than the
  product needs now.
- **Real-time collaborative editing (CRDT/OT):** out of scope; personal drafts
  remove the conflict instead of solving it.
- **Do not reset old data:** the old rows cannot be classified into meaningful
  versions; keeping them preserves the noise this ADR removes.
