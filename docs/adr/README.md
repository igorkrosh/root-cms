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

Planned, written together with the implementation: `0004` stack, `0005` content
model, `0006` admin frontend, `0007` agent API.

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
