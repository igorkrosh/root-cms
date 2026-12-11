/** The site id from `/sites/{site}/...`, or null outside a site route. */
export function siteIDFromPath(pathname: string): string | null {
    const match = /^\/sites\/([^/]+)(?:\/|$)/.exec(pathname);

    return match ? match[1] : null;
}

/** The page id from `/sites/{site}/pages/{page}/...`, or null. */
export function pageIDFromPath(pathname: string): string | null {
    const match = /^\/sites\/[^/]+\/pages\/([^/]+)/.exec(pathname);

    return match ? match[1] : null;
}

/** The type id from `/sites/{site}/page-types/{type}/...`, or null. */
export function typeIDFromPath(pathname: string): string | null {
    const match = /^\/sites\/[^/]+\/page-types\/([^/]+)/.exec(pathname);

    return match ? match[1] : null;
}

/** The pathname of an Inertia URL, without the query string or the hash. */
export function pathnameOf(url: string): string {
    return url.split(/[?#]/)[0] || '/';
}

/** Page numbers for a pagination control, with ellipses for long lists. */
export function pageNumbers(current: number, total: number): (number | 'ellipsis')[] {
    if (total <= 0) {
        return [];
    }
    if (total <= 7) {
        return Array.from({ length: total }, (_, index) => index + 1);
    }

    const pages: (number | 'ellipsis')[] = [1];
    const start = Math.max(2, current - 1);
    const end = Math.min(total - 1, current + 1);

    if (start > 2) {
        pages.push('ellipsis');
    }
    for (let page = start; page <= end; page += 1) {
        pages.push(page);
    }
    if (end < total - 1) {
        pages.push('ellipsis');
    }
    pages.push(total);

    return pages;
}
