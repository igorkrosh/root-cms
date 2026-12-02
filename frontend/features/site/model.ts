import type { components } from "@/shared/api/types.gen";

/** One site as the API returns it. */
export type Site = components["schemas"]["Site"];

/** A page of sites. */
export type SiteList = components["schemas"]["SiteList"];

/** Body of `POST /api/v1/sites`. */
export type CreateSiteRequest = components["schemas"]["CreateSiteRequest"];

/** The permission that allows creating and renaming sites. */
export const PERMISSION_SITE_MANAGE = "site:manage";

/** The site id from `/sites/[siteID]/...`, or null outside a site route. */
export function siteIDFromPath(pathname: string): string | null {
  const match = /^\/sites\/([^/]+)(?:\/|$)/.exec(pathname);
  return match ? match[1] : null;
}
