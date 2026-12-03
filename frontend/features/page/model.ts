import type { components } from "@/shared/api/types.gen";

/** One page as the API returns it. */
export type Page = components["schemas"]["Page"];

/** A page of pages. */
export type PageList = components["schemas"]["PageList"];

/** A page with the caller's draft and the published version. */
export type PageDetail = components["schemas"]["PageDetail"];

/** The caller's personal draft. */
export type PageDraft = components["schemas"]["PageDraft"];

/** One immutable version. */
export type PageVersion = components["schemas"]["PageVersion"];

/** The versions of a page. */
export type PageVersionList = components["schemas"]["PageVersionList"];

/** One block of a page. */
export type Block = components["schemas"]["Block"];

/** The search metadata of a draft or version. */
export type PageSEO = components["schemas"]["PageSEO"];

/** Body of `POST /api/v1/sites/{siteID}/pages`. */
export type CreatePageRequest = components["schemas"]["CreatePageRequest"];

/** Body of `PATCH /api/v1/sites/{siteID}/pages/{pageID}`. */
export type UpdatePageRequest = components["schemas"]["UpdatePageRequest"];

/** Body of `PUT /api/v1/sites/{siteID}/pages/{pageID}/draft`. */
export type SaveDraftRequest = components["schemas"]["SaveDraftRequest"];

/** Body of `POST /api/v1/sites/{siteID}/pages/{pageID}/draft/from-version`. */
export type StartDraftFromVersionRequest =
  components["schemas"]["StartDraftFromVersionRequest"];

/** Body of `POST /api/v1/sites/{siteID}/pages/{pageID}/draft/resolve`. */
export type ResolveDraftConflictRequest =
  components["schemas"]["ResolveDraftConflictRequest"];

/** The result of resolving a draft conflict. */
export type DraftResolution = components["schemas"]["DraftResolution"];

/** Body of `POST /api/v1/sites/{siteID}/pages/{pageID}/versions`. */
export type CreateVersionRequest = components["schemas"]["CreateVersionRequest"];

/** A short-lived link to a draft or version. */
export type PreviewLink = components["schemas"]["PreviewLink"];

/** The editable content of a draft. */
export type EditorState = {
  title: string;
  seo: PageSEO;
  blocks: Block[];
};

/** The permissions that allow editing and publishing pages. */
export const PERMISSION_CONTENT_WRITE = "content:write";
export const PERMISSION_CONTENT_PUBLISH = "content:publish";

/** Copies a draft into editor state; blocks are cloned so edits stay local. */
export function editorStateFromDraft(draft: PageDraft): EditorState {
  return {
    title: draft.title,
    seo: { ...draft.seo },
    blocks: cloneBlocks(draft.blocks),
  };
}

/** Copies a version into editor state. */
export function editorStateFromVersion(version: PageVersion): EditorState {
  return {
    title: version.title,
    seo: { ...version.seo },
    blocks: cloneBlocks(version.blocks),
  };
}

/** Two editor states are equal when their content is. */
export function sameContent(left: EditorState, right: EditorState): boolean {
  return (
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
