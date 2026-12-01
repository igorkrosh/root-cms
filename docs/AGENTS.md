# AGENTS.md — Documentation

## What it is

Human-readable documentation of Root CMS. Language is English; file names,
commands and OpenAPI keys are English.

## Structure

- `architecture.md` — containers, request flow, host resolution, rendering.
- `content-model.md` — pages, blocks, component props, patterns, revisions,
  publishing.
- `agents.md` — the agent API: tokens, scopes, idempotency, audit, MCP tools.
- `guides/` — instructions (local setup, deploy, custom domains).
- `adr/` — architecture decision records.
- `../api/openapi.yaml` — the REST contract. There is exactly one source of
  truth; documentation links to it instead of copying it.

## Rules

- One file — one topic; headings via `##` / `###`.
- Code and command examples are working and name the directory they run in.
- Link to code and OpenAPI, do not duplicate them.
- ADR: continuous numbering `NNNN`, status and date are mandatory. An accepted
  ADR is not edited in substance — a change is a new ADR that references the one
  it replaces. Stale factual references (technology name, path, version) are
  updated in place without changing the decision.
- An API change updates `api/openapi.yaml` in the same commit, then regenerates
  the code.
- While the scaffold is not implemented, files describe the target state; mark
  commands that do not exist yet as "appears with the implementation".

## ADR seeds

- `0001` — stack: Gin, pgx, sqlc, goose, templ, river, Redis; why not an ORM.
- `0002` — content model: typed blocks, compile-time components, no runtime
  templates.
- `0003` — multi-site: shared database, RLS, host resolution, custom domains.
- `0004` — admin frontend: Next.js App Router, HeroUI v3, schema-driven editor.
- `0005` — agent API: OpenAPI as source of truth, MCP adapter, scopes and audit.
