import type { components } from "@/shared/api/types.gen";

/** One page as the API returns it. */
export type Page = components["schemas"]["Page"];

/** The lifecycle of a page. */
export type PageStatus = Page["status"];

/** A page of pages. */
export type PageList = components["schemas"]["PageList"];

/** A page with the version it rolls out. */
export type PageDetail = components["schemas"]["PageDetail"];

/** One mutable version. */
export type PageVersion = components["schemas"]["PageVersion"];

/** The versions of a page. */
export type PageVersionList = components["schemas"]["PageVersionList"];

/** One block of a page. */
export type Block = components["schemas"]["Block"];

/** The search metadata of a version. */
export type PageSEO = components["schemas"]["PageSEO"];

/** Body of `POST /api/v1/sites/{siteID}/pages`. */
export type CreatePageRequest = components["schemas"]["CreatePageRequest"];

/** Body of `PATCH /api/v1/sites/{siteID}/pages/{pageID}`. */
export type UpdatePageRequest = components["schemas"]["UpdatePageRequest"];

/** Body of `POST /api/v1/sites/{siteID}/pages/{pageID}/versions`. */
export type CreateVersionRequest = components["schemas"]["CreateVersionRequest"];

/** Body of `PUT /api/v1/sites/{siteID}/pages/{pageID}/versions/{versionID}`. */
export type SaveVersionRequest = components["schemas"]["SaveVersionRequest"];

/** A short-lived link to a version. */
export type PreviewLink = components["schemas"]["PreviewLink"];

/** The editable content of a version. */
export type EditorState = {
  name: string;
  title: string;
  seo: PageSEO;
  blocks: Block[];
};

/** The permissions that allow editing and publishing pages. */
export const PERMISSION_CONTENT_WRITE = "content:write";
export const PERMISSION_CONTENT_PUBLISH = "content:publish";

/** Copies a version into editor state; blocks are cloned so edits stay local. */
export function editorStateFromVersion(version: PageVersion): EditorState {
  return {
    name: version.name,
    title: version.title,
    seo: { ...version.seo },
    blocks: cloneBlocks(version.blocks),
  };
}

/** Two editor states are equal when their content is. */
export function sameContent(left: EditorState, right: EditorState): boolean {
  return (
    left.name === right.name &&
    left.title === right.title &&
    left.seo.title === right.seo.title &&
    left.seo.description === right.seo.description &&
    JSON.stringify(left.blocks) === JSON.stringify(right.blocks)
  );
}

function cloneBlocks(blocks: Block[]): Block[] {
  return blocks.map((block) => ({
    ...block,
    props: JSON.parse(JSON.stringify(block.props)) as Block["props"],
  }));
}

/** Page numbers for the pagination control, with ellipses for long lists. */
export function pageNumbers(current: number, total: number): (number | "ellipsis")[] {
  if (total <= 0) {
    return [];
  }
  if (total <= 7) {
    return Array.from({ length: total }, (_, index) => index + 1);
  }

  const pages: (number | "ellipsis")[] = [1];
  const start = Math.max(2, current - 1);
  const end = Math.min(total - 1, current + 1);

  if (start > 2) {
    pages.push("ellipsis");
  }
  for (let page = start; page <= end; page += 1) {
    pages.push(page);
  }
  if (end < total - 1) {
    pages.push("ellipsis");
  }
  pages.push(total);

  return pages;
}

/**
 * The preview URL on the site's host. The API builds it for the default HTTPS
 * port; in development the current port has to be kept.
 */
export function previewURL(link: PreviewLink, host?: string, port?: string): string {
  if (!host) {
    return link.url;
  }

  return `https://${host}${port ? `:${port}` : ""}${link.path}`;
}

/** The page id from `/sites/[siteID]/pages/[pageID]/...`, or null. */
export function pageIDFromPath(pathname: string): string | null {
  const match = /^\/sites\/[^/]+\/pages\/([^/]+)/.exec(pathname);
  return match ? match[1] : null;
}

/** The message the API or network layer gave, with a page-specific fallback. */
export function pageErrorMessage(error: unknown, fallback: string): string {
  if (error instanceof Error && error.message) {
    return error.message;
  }

  return fallback;
}
