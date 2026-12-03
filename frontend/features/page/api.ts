import { apiRequest } from "@/shared/api/client";

import type {
  CreatePageRequest,
  CreateVersionRequest,
  DraftResolution,
  Page,
  PageDetail,
  PageDraft,
  PageList,
  PageVersion,
  PageVersionList,
  PreviewLink,
  ResolveDraftConflictRequest,
  SaveDraftRequest,
  StartDraftFromVersionRequest,
  UpdatePageRequest,
} from "./model";

export const PAGE_SIZE = 10;

export const pageKeys = {
  all: (siteID: string) => ["sites", siteID, "pages"] as const,
  list: (siteID: string) => [...pageKeys.all(siteID), "list"] as const,
  listPage: (siteID: string, page: number, pageSize: number) =>
    [...pageKeys.list(siteID), page, pageSize] as const,
  detail: (siteID: string, pageID: string) =>
    [...pageKeys.all(siteID), "detail", pageID] as const,
  versions: (siteID: string, pageID: string) =>
    [...pageKeys.all(siteID), "versions", pageID] as const,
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

/** PUT /api/v1/sites/{siteID}/pages/{pageID}/draft */
export function saveDraft(
  siteID: string,
  pageID: string,
  input: SaveDraftRequest,
): Promise<PageDraft> {
  return apiRequest<PageDraft>(
    `/v1/sites/${encodeURIComponent(siteID)}/pages/${encodeURIComponent(pageID)}/draft`,
    { method: "PUT", body: JSON.stringify(input) },
  );
}

/** DELETE /api/v1/sites/{siteID}/pages/{pageID}/draft */
export function deleteDraft(siteID: string, pageID: string): Promise<void> {
  return apiRequest<void>(
    `/v1/sites/${encodeURIComponent(siteID)}/pages/${encodeURIComponent(pageID)}/draft`,
    { method: "DELETE" },
  );
}

/** POST /api/v1/sites/{siteID}/pages/{pageID}/draft/from-version */
export function startDraftFromVersion(
  siteID: string,
  pageID: string,
  input: StartDraftFromVersionRequest,
): Promise<PageDraft> {
  return apiRequest<PageDraft>(
    `/v1/sites/${encodeURIComponent(siteID)}/pages/${encodeURIComponent(pageID)}/draft/from-version`,
    { method: "POST", body: JSON.stringify(input) },
  );
}

/** POST /api/v1/sites/{siteID}/pages/{pageID}/draft/resolve */
export function resolveDraftConflict(
  siteID: string,
  pageID: string,
  input: ResolveDraftConflictRequest,
): Promise<DraftResolution> {
  return apiRequest<DraftResolution>(
    `/v1/sites/${encodeURIComponent(siteID)}/pages/${encodeURIComponent(pageID)}/draft/resolve`,
    { method: "POST", body: JSON.stringify(input) },
  );
}

/** GET /api/v1/sites/{siteID}/pages/{pageID}/versions */
export function fetchVersions(
  siteID: string,
  pageID: string,
): Promise<PageVersionList> {
  return apiRequest<PageVersionList>(
    `/v1/sites/${encodeURIComponent(siteID)}/pages/${encodeURIComponent(pageID)}/versions`,
  );
}

/** POST /api/v1/sites/{siteID}/pages/{pageID}/versions */
export function createVersion(
  siteID: string,
  pageID: string,
  input: CreateVersionRequest,
): Promise<PageVersion> {
  return apiRequest<PageVersion>(
    `/v1/sites/${encodeURIComponent(siteID)}/pages/${encodeURIComponent(pageID)}/versions`,
    { method: "POST", body: JSON.stringify(input) },
  );
}

/** DELETE /api/v1/sites/{siteID}/pages/{pageID}/versions/{versionID} */
export function deleteVersion(
  siteID: string,
  pageID: string,
  versionID: string,
  confirm: boolean,
): Promise<void> {
  return apiRequest<void>(
    `/v1/sites/${encodeURIComponent(siteID)}/pages/${encodeURIComponent(pageID)}/versions/${encodeURIComponent(versionID)}?confirm=${confirm}`,
    { method: "DELETE" },
  );
}

/** POST /api/v1/sites/{siteID}/pages/{pageID}/publish */
export function publishPage(
  siteID: string,
  pageID: string,
  versionID?: string,
): Promise<Page> {
  return apiRequest<Page>(
    `/v1/sites/${encodeURIComponent(siteID)}/pages/${encodeURIComponent(pageID)}/publish`,
    {
      method: "POST",
      body: JSON.stringify(versionID ? { version_id: versionID } : {}),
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

/** POST /api/v1/sites/{siteID}/pages/{pageID}/preview */
export function createPagePreview(
  siteID: string,
  pageID: string,
  versionID?: string,
): Promise<PreviewLink> {
  return apiRequest<PreviewLink>(
    `/v1/sites/${encodeURIComponent(siteID)}/pages/${encodeURIComponent(pageID)}/preview`,
    {
      method: "POST",
      body: JSON.stringify(versionID ? { version_id: versionID } : {}),
    },
  );
}
