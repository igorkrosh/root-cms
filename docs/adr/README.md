# Architecture Decision Records

One file per decision that shapes the codebase. An agent reads these to learn
why the project looks the way it does before changing it; `AGENTS.md` states the
rules, an ADR explains the reasoning behind them.

## Index

| ADR | Decision | Status |
|---|---|---|
| [0001](0001-apache-2-0-license.md) | Apache-2.0 license | accepted |
| [0002](0002-admin-authentication.md) | Admin authentication: opaque cookie sessions, Argon2id, RBAC | accepted |
| [0003](0003-multi-site.md) | Multi-site: shared schema, memberships and RLS | accepted |
| [0004](0004-site-deletion-and-domains.md) | Site deletion and domains: hard delete, primary is the oldest domain | accepted |
| [0005](0005-backend-stack.md) | Backend stack: Go, Gin, pgx, sqlc, goose, templ, river, Redis | superseded by 0014 |
| [0006](0006-admin-frontend.md) | Admin frontend: Next.js App Router, HeroUI v3, TanStack Query | superseded by 0014 |
| [0007](0007-content-model.md) | Content model: typed blocks, immutable revisions, explicit publishing | superseded by 0009 |
| [0008](0008-draft-preview.md) | Draft preview: signed short-lived bearer links, no-store and noindex | accepted |
| [0009](0009-personal-drafts-and-versions.md) | Personal drafts, explicit versions and publish anchors | superseded by 0010 |
| [0010](0010-mutable-versions-and-page-status.md) | Mutable versions, page status and explicit roll-out | accepted |
| [0011](0011-explicit-save.md) | Explicit save in the page editor, no autosave | accepted |
| [0012](0012-pinned-pattern-versions.md) | Patterns as pinned immutable versions with an explicit roll-out | superseded by 0013 |
| [0013](0013-page-templates.md) | Page templates: fixed structure, page-owned content, explicit roll-out | superseded by 0015 |
| [0014](0014-laravel-go-backend.md) | Laravel Go backend and Inertia admin panel | accepted; supersedes 0005 and 0006 |
| [0015](0015-page-types.md) | Page types: site-scoped layout and text variables | accepted; supersedes 0013; versioning superseded by 0016; global layouts superseded by 0019 |
| [0016](0016-page-type-versions.md) | Versioned page types: active version, explicit rollout and per-page pins | accepted; supersedes the versioning part of 0015 |
| [0017](0017-go-extension-package.md) | Go extension package, client extensions directory and embedded admin assets | accepted; extension layouts superseded by 0019 |
| [0018](0018-go-module-release-tags.md) | Go module release tags carry built admin assets | accepted |
| [0019](0019-site-themes.md) | Site themes and theme-scoped layouts | accepted |

Planned, written together with the implementation: agent API.
The number is assigned when the ADR is written, so it has none yet.

## Rules

- File name: `NNNN-kebab-title.md`; numbers are contiguous, no gaps.
- Written when the decision is made, not retroactively. The date is the decision
  date.
- An accepted ADR is not rewritten. A change of decision is a new ADR with
  `Supersedes: NNNN`; the old one gets `Status: superseded by NNNN`.
- Keep it short: context, decision, consequences, alternatives. No code listings
  that duplicate the repository.
- Stale factual references (a path, a version) are corrected in place without
  changing the decision.
