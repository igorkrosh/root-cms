# 0011 — Explicit save in the page editor

- Status: accepted
- Date: 2026-12-05

## Context

ADR 0010 made versions mutable and shared: a version is one editable object,
and editing the version a page rolls out changes the public site immediately.
The editor autosaved it 1.2 seconds after the last change.

Autosave made every pause in typing a write to the live version. It hid the
difference between editing and publishing, produced unnecessary writes, and
made it easy to lose local changes when the selected version changed or the
editor was left. The product wants the edit to be an explicit action.

## Decision

- **No autosave.** Typing changes local browser state only. The Save button or
  Ctrl/Cmd+S writes the selected version through `PUT /versions/{id}`.
- **Save is enabled only when it can succeed:** there are changes, the title is
  not blank, no save is in flight and there is no conflict.
- **The header states the save state:** saved, unsaved changes, saving or
  conflict. The `revision` counter stays internal.
- **A stale revision is a conflict, not a merge.** `409 version_conflict` stops
  saving and offers Reload or Save my copy as a new version; the second creates
  a version from the local content.
- **Actions use server content.** Preview, roll-out, fork and version switching
  are disabled or confirmed while there are unsaved changes; they never act on
  content the API has not seen.
- **Leaving loses work only after confirmation.** Reload, closing the tab,
  internal link clicks and switching versions ask first. The browser warning is
  best effort; a crash can still lose unsaved changes.
- **The API does not change.** A version is still written in place with
  optimistic locking; only the client stops writing on a timer.

## Consequences

- The public site changes only when someone presses Save (or rolls out a
  version), which matches the explicit publishing model.
- Writes drop to one per intentional save instead of one per edit pause.
- There is no autosave recovery. A crash, or a navigation the editor does not
  intercept (programmatic navigation such as the site switcher or sign-out), can
  lose local changes; the confirmations are best effort.
- The editor keeps the last saved content next to the edited content, so the
  save state, conflict handling and reset-on-reload stay a client concern.

## Alternatives

- **A longer autosave debounce:** fewer writes, but editing still publishes
  without an explicit action and the live page can change from typing alone.
- **Autosave into local storage:** keeps a recovery copy without writing the
  server, but adds storage versioning and a restore UI for a case confirmation
  already covers.
- **Autosave drafts on the server:** reintroduces the personal-draft object that
  ADR 0010 removed.
