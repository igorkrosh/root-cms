import { apiRequest } from "@/shared/api/client";

import type {
  CreatePageRequest,
  Page,
  PageDetail,
  PageList,
  PageRevision,
  PageRevisionList,
  PreviewLink,
  SavePageRevisionRequest,
  UpdatePageRequest,
} from "./model";

export const PAGE_SIZE = 10;

export const pageKeys = {
  all: (siteID: string) => ["sites", siteID, "pages"] as const,
  // The list key without page numbers is the prefix every invalidation uses.
  list: (siteID: string) => [...pageKeys.all(siteID), "list"] as const,
  listPage: (siteID: string, page: number, pageSize: number) =>
    [...pageKeys.list(siteID), page, pageSize] as const,
  detail: (siteID: string, pageID: string) =>
    [...pageKeys.all(siteID), "detail", pageID] as const,
  revisions: (siteID: string, pageID: string) =>
    [...pageKeys.all(siteID), "revisions", pageID] as const,
};

/** GET /api/v1/sites/{siteID}/pages?limit=&offset= */
export function fetchPages(
  siteID: string,
  page: number,
  pageSize: number = PAGE_SIZE,
): Promise<PageList> {
  const offset = (page - 1) * pageSize;

  return apiRequest<PageList>(
    `/v1/sites/${encodeURIComponent(siteID)}/pages?limit=${pageSize}&offset=${offset}`,
  );
}

/** GET /api/v1/sites/{siteID}/pages/{pageID} */
export function fetchPage(siteID: string, pageID: string): Promise<PageDetail> {
  return apiRequest<PageDetail>(
    `/v1/sites/${encodeURIComponent(siteID)}/pages/${encodeURIComponent(pageID)}`,
  );
}

/** POST /api/v1/sites/{siteID}/pages */
export function createPage(
  siteID: string,
  input: CreatePageRequest,
): Promise<PageDetail> {
  return apiRequest<PageDetail>(`/v1/sites/${encodeURIComponent(siteID)}/pages`, {
    method: "POST",
    body: JSON.stringify(input),
  });
}

/** PATCH /api/v1/sites/{siteID}/pages/{pageID} */
export function updatePagePath(
  siteID: string,
  pageID: string,
  input: UpdatePageRequest,
): Promise<Page> {
  return apiRequest<Page>(
    `/v1/sites/${encodeURIComponent(siteID)}/pages/${encodeURIComponent(pageID)}`,
    { method: "PATCH", body: JSON.stringify(input) },
  );
}

/** DELETE /api/v1/sites/{siteID}/pages/{pageID} */
export function deletePage(siteID: string, pageID: string): Promise<void> {
  return apiRequest<void>(
    `/v1/sites/${encodeURIComponent(siteID)}/pages/${encodeURIComponent(pageID)}`,
    { method: "DELETE" },
  );
}

/** GET /api/v1/sites/{siteID}/pages/{pageID}/revisions */
export function fetchRevisions(
  siteID: string,
  pageID: string,
): Promise<PageRevisionList> {
  return apiRequest<PageRevisionList>(
    `/v1/sites/${encodeURIComponent(siteID)}/pages/${encodeURIComponent(pageID)}/revisions`,
  );
}

/** POST /api/v1/sites/{siteID}/pages/{pageID}/revisions */
export function saveRevision(
  siteID: string,
  pageID: string,
  input: SavePageRevisionRequest,
): Promise<PageRevision> {
  return apiRequest<PageRevision>(
    `/v1/sites/${encodeURIComponent(siteID)}/pages/${encodeURIComponent(pageID)}/revisions`,
    { method: "POST", body: JSON.stringify(input) },
  );
}

/** POST /api/v1/sites/{siteID}/pages/{pageID}/publish */
export function publishPage(
  siteID: string,
  pageID: string,
  revisionID?: string,
): Promise<Page> {
  return apiRequest<Page>(
    `/v1/sites/${encodeURIComponent(siteID)}/pages/${encodeURIComponent(pageID)}/publish`,
    {
      method: "POST",
      body: JSON.stringify(revisionID ? { revision_id: revisionID } : {}),
    },
  );
}

/** POST /api/v1/sites/{siteID}/pages/{pageID}/preview */
export function createPagePreview(
  siteID: string,
  pageID: string,
  revisionID?: string,
): Promise<PreviewLink> {
  return apiRequest<PreviewLink>(
    `/v1/sites/${encodeURIComponent(siteID)}/pages/${encodeURIComponent(pageID)}/preview`,
    {
      method: "POST",
      body: JSON.stringify(revisionID ? { revision_id: revisionID } : {}),
    },
  );
}

/** POST /api/v1/sites/{siteID}/pages/{pageID}/unpublish */
export function unpublishPage(siteID: string, pageID: string): Promise<Page> {
  return apiRequest<Page>(
    `/v1/sites/${encodeURIComponent(siteID)}/pages/${encodeURIComponent(pageID)}/unpublish`,
    { method: "POST", body: JSON.stringify({}) },
  );
}
