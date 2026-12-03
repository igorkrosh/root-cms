import type { components } from "@/shared/api/types.gen";

/** One page as the API returns it. */
export type Page = components["schemas"]["Page"];

/** A page of pages. */
export type PageList = components["schemas"]["PageList"];

/** A page with its current draft. */
export type PageDetail = components["schemas"]["PageDetail"];

/** One immutable revision. */
export type PageRevision = components["schemas"]["PageRevision"];

/** The revisions of a page. */
export type PageRevisionList = components["schemas"]["PageRevisionList"];

/** One block of a page. */
export type Block = components["schemas"]["Block"];

/** The search metadata of a revision. */
export type PageSEO = components["schemas"]["PageSEO"];

/** Body of `POST /api/v1/sites/{siteID}/pages`. */
export type CreatePageRequest = components["schemas"]["CreatePageRequest"];

/** Body of `PATCH /api/v1/sites/{siteID}/pages/{pageID}`. */
export type UpdatePageRequest = components["schemas"]["UpdatePageRequest"];

/** Body of `POST /api/v1/sites/{siteID}/pages/{pageID}/revisions`. */
export type SavePageRevisionRequest = components["schemas"]["SavePageRevisionRequest"];

/** A short-lived link to an unpublished revision. */
export type PreviewLink = components["schemas"]["PreviewLink"];

/** The editable state of a page. */
export type EditorState = {
  title: string;
  seo: PageSEO;
  blocks: Block[];
  message: string;
};

/** The permissions that allow editing and publishing pages. */
export const PERMISSION_CONTENT_WRITE = "content:write";
export const PERMISSION_CONTENT_PUBLISH = "content:publish";

/** Copies a revision into editor state; blocks are cloned so edits stay local. */
export function editorStateFromRevision(revision: PageRevision): EditorState {
  return {
    title: revision.title,
    seo: { ...revision.seo },
    blocks: revision.blocks.map((block) => ({
      ...block,
      props: JSON.parse(JSON.stringify(block.props)) as Block["props"],
    })),
    message: "",
  };
}

/** Two editor states are equal when their content is; the message is a hint. */
export function sameContent(left: EditorState, right: EditorState): boolean {
  return (
    left.title === right.title &&
    left.seo.title === right.seo.title &&
    left.seo.description === right.seo.description &&
    JSON.stringify(left.blocks) === JSON.stringify(right.blocks)
  );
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
