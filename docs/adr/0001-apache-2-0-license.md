# 0001 — Apache-2.0 license

- **Status:** accepted
- **Date:** 2026-12-01

## Context

Root CMS is an agentic-first, multi-site CMS distributed as source and run as a
service. Themes and components are Go code compiled into the binary
(`backend/theme/`), so a theme is part of the program, not a separable plugin.
Revenue is expected from hosting and support, not from selling the code.

The license has to answer three questions: may a competitor run this as a
service, may a client keep a custom theme private, and can the project change
its mind later.

## Decision

Root CMS is licensed under the Apache License, Version 2.0. `NOTICE` carries the
copyright attribution and must be preserved by derivatives. No CLA or DCO is
required yet: contributions are accepted under Apache-2.0 only.

## Consequences

- Forks, including closed-source forks and hosted services, are allowed. The
  project has no protection against a competitor hosting a rebranded copy.
- Contributors grant an explicit patent license, and patent litigation against
  the project terminates the aggressor's rights (§3).
- Trademark rights are not granted (§6): a fork must ship under its own name and
  logo. Real brand protection requires registering the mark; the license only
  withholds permission.
- Client themes can stay closed, which fits the compiled-theme architecture.
- Because Apache-2.0 is permissive, the project can later be distributed under
  AGPL-3.0 (Apache-2.0 is compatible with AGPLv3) while it owns all
  contributions. Moving to a commercial license is NOT possible without a CLA,
  so it must be introduced before the first external pull request.
- Dependencies must stay Apache-compatible: GPL, AGPL and SSPL are rejected.
- Vendored third-party files (`.agents/skills/`) keep their own licenses.

## Alternatives

- **MIT** — the simplest license and compatible with GPLv2 projects, but it
  gives no patent grant and no patent retaliation, which corporate users care
  about. The extra GPLv2 compatibility buys nothing for a CMS that is deployed
  as a service rather than embedded as a library.
- **AGPL-3.0** — the only option that forces a hosted fork to publish its
  changes. Rejected because it would also force publication of every client
  theme compiled into the binary, and because AGPL is commonly banned by
  corporate dependency policies, cutting off the customers the project targets.
- **AGPL-3.0 plus a commercial license** — the open-core model. Rejected for
  now: it requires a CLA from day one, and the licensing overhead is not
  justified before there is a paying customer.
- **Proprietary** — no community, no external themes, and a public repository
  would make no sense.
