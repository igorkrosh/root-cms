/** One crumb of the content header; the last one is the current page. */
export type Crumb = {
  label: string;
  href?: string;
};

/** Labels that a humanized path segment cannot produce. */
const ROUTE_LABELS: Record<string, string> = {
  "/": "Dashboard",
  "/profile": "Profile",
};

function humanize(segment: string): string {
  const words = segment.replace(/-/g, " ");
  return words.charAt(0).toUpperCase() + words.slice(1);
}

/**
 * Breadcrumbs for the admin content header, derived from the pathname. Every
 * crumb but the last is a link; unknown segments are humanized so a new route
 * shows up without extra wiring. `labels` overrides a full path with a name the
 * URL cannot provide (a site, later a page), keeping this module data-free.
 */
export function breadcrumbsFor(
  pathname: string,
  labels: Record<string, string> = {},
): Crumb[] {
  const path = pathname.replace(/\/+$/, "") || "/";

  if (path === "/") {
    return [{ label: ROUTE_LABELS["/"] }];
  }

  const segments = path.split("/").filter(Boolean);
  let accumulated = "";

  return segments.map((segment, index) => {
    accumulated += `/${segment}`;

    return {
      label:
        labels[accumulated] ??
        ROUTE_LABELS[accumulated] ??
        humanize(segment),
      href: index < segments.length - 1 ? accumulated : undefined,
    };
  });
}
