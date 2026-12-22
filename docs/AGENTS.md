# AGENTS.md — Documentation

## What it is

Human-readable documentation of Root CMS. Language is English; file names,
commands and OpenAPI keys are English.

## Structure

- `architecture.md` — containers, request flow, host resolution, rendering.
- `content-model.md` — pages, status, blocks, component props, mutable
  versions, publishing.
- `agents.md` — the agent API: tokens, scopes, idempotency, audit, MCP tools.
- `roadmap.md` — release milestones for the core module and the 1.0 bar.
- `guides/` — instructions (local setup, deploy, custom domains).
- `adr/` — architecture decision records; index and naming rules in
  `adr/README.md`.
- `../api/openapi.yaml` — the REST contract. There is exactly one source of
  truth; documentation links to it instead of copying it.

## Rules

- One file — one topic; headings via `##` / `###`.
- Code and command examples are working and name the directory they run in.
- Link to code and OpenAPI, do not duplicate them.
- ADR: continuous numbering `NNNN`, status and date are mandatory, no gaps. An
  ADR is written when the decision is made, not retroactively. An accepted ADR
  is not edited in substance — a change is a new ADR that references the one it
  replaces. Stale factual references (technology name, path, version) are
  updated in place without changing the decision.
- An API change updates `api/openapi.yaml` in the same commit, then regenerates
  the code.
- While the scaffold is not implemented, files describe the target state; mark
  commands that do not exist yet as "appears with the implementation".

## ADR seeds

Decided: `0001` — Apache-2.0 license (see `adr/0001-apache-2-0-license.md`);
`0002` — admin authentication; `0003` — multi-site, memberships and RLS;
`0004` — site deletion and domains; `0005` — backend stack; `0006` — admin
frontend; `0007` — content model: typed blocks and explicit publishing
(superseded by 0009); `0008` — draft preview: signed short-lived links;
`0009` — personal drafts, explicit versions and publish anchors (superseded by
0010); `0010` — mutable versions and page status; `0014` — Laravel Go backend
and Inertia admin panel (supersedes 0005 and 0006); `0015` — page types;
`0016` — versioned page types (supersedes the versioning part of 0015).

Planned, written together with the implementation:

- agent API: OpenAPI as source of truth, MCP adapter, scopes and audit.

Numbers are assigned when an ADR is written; the agent API stays unnumbered.
