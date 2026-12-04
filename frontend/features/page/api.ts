import { apiRequest } from "@/shared/api/client";

import type {
  CreatePageRequest,
  CreateVersionRequest,
  Page,
  PageDetail,
  PageList,
  PageVersion,
  PageVersionList,
  PreviewLink,
  SaveVersionRequest,
  UpdatePageRequest,
} from "./model";

export const PAGE_SIZE = 10;
export const VERSIONS_PAGE_SIZE = 10;

export const pageKeys = {
  all: (siteID: string) => ["sites", siteID, "pages"] as const,
  list: (siteID: string) => [...pageKeys.all(siteID), "list"] as const,
  listPage: (siteID: string, page: number, pageSize: number) =>
    [...pageKeys.list(siteID), page, pageSize] as const,
  detail: (siteID: string, pageID: string) =>
    [...pageKeys.all(siteID), "detail", pageID] as const,
  versions: (siteID: string, pageID: string) =>
    [...pageKeys.all(siteID), "versions", pageID] as const,
  versionsPage: (siteID: string, pageID: string, page: number, pageSize: number) =>
    [...pageKeys.versions(siteID, pageID), page, pageSize] as const,
  version: (siteID: string, pageID: string, versionID: string) =>
    [...pageKeys.versions(siteID, pageID), "one", versionID] as const,
};

const pagePath = (siteID: string, pageID: string) =>
  `/v1/sites/${encodeURIComponent(siteID)}/pages/${encodeURIComponent(pageID)}`;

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
  return apiRequest<PageDetail>(pagePath(siteID, pageID));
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
  return apiRequest<Page>(pagePath(siteID, pageID), {
    method: "PATCH",
    body: JSON.stringify(input),
  });
}

/** DELETE /api/v1/sites/{siteID}/pages/{pageID} */
export function deletePage(siteID: string, pageID: string): Promise<void> {
  return apiRequest<void>(pagePath(siteID, pageID), { method: "DELETE" });
}

/** GET /api/v1/sites/{siteID}/pages/{pageID}/versions?limit=&offset= */
export function fetchVersions(
  siteID: string,
  pageID: string,
  page: number,
  pageSize: number = VERSIONS_PAGE_SIZE,
): Promise<PageVersionList> {
  const offset = (page - 1) * pageSize;

  return apiRequest<PageVersionList>(
    `${pagePath(siteID, pageID)}/versions?limit=${pageSize}&offset=${offset}`,
  );
}

/** GET /api/v1/sites/{siteID}/pages/{pageID}/versions/{versionID} */
export function fetchVersion(
  siteID: string,
  pageID: string,
  versionID: string,
): Promise<PageVersion> {
  return apiRequest<PageVersion>(
    `${pagePath(siteID, pageID)}/versions/${encodeURIComponent(versionID)}`,
  );
}

/** POST /api/v1/sites/{siteID}/pages/{pageID}/versions */
export function createVersion(
  siteID: string,
  pageID: string,
  input: CreateVersionRequest,
): Promise<PageVersion> {
  return apiRequest<PageVersion>(`${pagePath(siteID, pageID)}/versions`, {
    method: "POST",
    body: JSON.stringify(input),
  });
}

/** PUT /api/v1/sites/{siteID}/pages/{pageID}/versions/{versionID} */
export function saveVersion(
  siteID: string,
  pageID: string,
  versionID: string,
  input: SaveVersionRequest,
): Promise<PageVersion> {
  return apiRequest<PageVersion>(
    `${pagePath(siteID, pageID)}/versions/${encodeURIComponent(versionID)}`,
    { method: "PUT", body: JSON.stringify(input) },
  );
}

/** DELETE /api/v1/sites/{siteID}/pages/{pageID}/versions/{versionID} */
export function deleteVersion(
  siteID: string,
  pageID: string,
  versionID: string,
): Promise<void> {
  return apiRequest<void>(
    `${pagePath(siteID, pageID)}/versions/${encodeURIComponent(versionID)}`,
    { method: "DELETE" },
  );
}

/** POST /api/v1/sites/{siteID}/pages/{pageID}/publish */
export function publishPage(
  siteID: string,
  pageID: string,
  versionID: string,
): Promise<Page> {
  return apiRequest<Page>(`${pagePath(siteID, pageID)}/publish`, {
    method: "POST",
    body: JSON.stringify({ version_id: versionID }),
  });
}

/** POST /api/v1/sites/{siteID}/pages/{pageID}/hide */
export function hidePage(siteID: string, pageID: string): Promise<Page> {
  return apiRequest<Page>(`${pagePath(siteID, pageID)}/hide`, {
    method: "POST",
    body: JSON.stringify({}),
  });
}

/** POST /api/v1/sites/{siteID}/pages/{pageID}/preview */
export function createPagePreview(
  siteID: string,
  pageID: string,
  versionID: string,
): Promise<PreviewLink> {
  return apiRequest<PreviewLink>(`${pagePath(siteID, pageID)}/preview`, {
    method: "POST",
    body: JSON.stringify({ version_id: versionID }),
  });
}
