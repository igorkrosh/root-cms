# 0004 — Site deletion and domains

- Status: accepted
- Date: 2026-12-02

## Context

A site is created with one domain and can be renamed, but there was no way to
delete it, add another domain or detach one. Deleting a site destroys content,
so the operation needs a clear, deliberate contract. Domains are the public
address of the site: adding one must work without a Caddy change, and a site
must never be left without an address.

## Decision

- **Hard delete, no archive.** `DELETE /api/v1/sites/{siteID}` removes the site
  and, by cascade, its domains, memberships and (later) content. The admin panel
  asks the operator to type the site name before enabling the button. There is
  no `archived_at` flag: recovery is a database backup, and the panel says the
  operation cannot be undone. A soft delete would force every content query and
  every RLS policy to filter archived rows, for a feature nobody asked for.
- **Domains are a list.** `GET/POST /api/v1/sites/{siteID}/domains` and
  `DELETE /api/v1/sites/{siteID}/domains/{host}` manage the hosts. Adding a
  domain needs no deploy; the on-demand TLS ask already consults
  `site_domains`, so the certificate is issued on first request.
- **The primary domain is the oldest one.** `Site.host` is the first domain by
  `created_at` (then `host`). Removing the primary promotes the next oldest;
  there is no `is_primary` column to keep in sync.
- **A site keeps at least one domain.** Removing the last one answers
  `409 last_domain`. The repository locks the site's domain rows while removing,
  so two concurrent removals cannot empty the list.
- **Renaming a site does not touch its domains.** Name and hosts are separate
  operations; a host is never edited in place.
- **Everything is `site:manage`.** Delete, rename and all domain operations
  require the permission, including the domain list, because it is site
  settings, not content.
- **A removed domain is freed.** Its row is gone, so another site may claim it;
  Caddy stops renewing the certificate and it expires.

## Consequences

- Deleting a site is irreversible in the API. The UI confirmation is the only
  guard rail; backups are the recovery path.
- Removing a domain immediately changes which host resolves to the site; the
  previous host returns `404` and gets no new certificate.
- The site settings screen is the place for name, domains and deletion; the
  sites list stays a navigation surface.
- If a real need for undo appears, the preferred addition is a `deleted_sites`
  snapshot table written before the delete, not a flag on the live tables.

## Alternatives

- **Soft delete (`archived_at`):** rejected — every site-scoped query and RLS
  policy would have to exclude archived rows, and hosts would need an explicit
  release rule.
- **Separate `deleted_sites` snapshot written on delete:** deferred; it is the
  right shape if undo becomes a requirement, but it adds storage and a restore
  flow now for no current user.
- **`is_primary` on `site_domains`:** rejected — one more invariant to enforce;
  "oldest wins" is deterministic and needs no mutation when a host is removed.
- **Editing the primary host in place:** rejected — it is a remove plus an add,
  and doing both in a single field hides the destructive half.
