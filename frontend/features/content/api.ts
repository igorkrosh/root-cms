import { apiRequest } from "@/shared/api/client";

import type {
  ComponentList,
  CreatePageTemplateRequest,
  PageTemplate,
  PageTemplateList,
  PageTemplateRollout,
  PageTemplateUsageList,
  PageTemplateVersion,
  PageTemplateVersionList,
  UpdatePageTemplateRequest,
} from "./model";

/** Page templates fit a small table; the backend caps the page size at 100. */
export const TEMPLATES_PAGE_SIZE = 20;

/** Template versions use the same small page size as page versions. */
export const TEMPLATE_VERSIONS_PAGE_SIZE = 10;

export const contentKeys = {
  all: ["content"] as const,
  components: () => [...contentKeys.all, "components"] as const,
  templates: (siteID: string) => [...contentKeys.all, "templates", siteID] as const,
  templatesPage: (siteID: string, page: number, pageSize: number) =>
    [...contentKeys.templates(siteID), "page", page, pageSize] as const,
  template: (siteID: string, templateID: string) =>
    [...contentKeys.templates(siteID), "template", templateID] as const,
  usages: (siteID: string, templateID: string, page: number, pageSize: number) =>
    [...contentKeys.template(siteID, templateID), "usages", page, pageSize] as const,
  rollout: (siteID: string, templateID: string, rolloutID: string) =>
    [...contentKeys.template(siteID, templateID), "rollout", rolloutID] as const,
  versions: (siteID: string, templateID: string) =>
    [...contentKeys.template(siteID, templateID), "versions"] as const,
  versionsPage: (siteID: string, templateID: string, page: number, pageSize: number) =>
    [...contentKeys.versions(siteID, templateID), "page", page, pageSize] as const,
  version: (siteID: string, templateID: string, versionID: string) =>
    [...contentKeys.versions(siteID, templateID), "one", versionID] as const,
};

/** GET /api/v1/components */
export function fetchComponents(): Promise<ComponentList> {
  return apiRequest<ComponentList>("/v1/components");
}

function templatesPath(siteID: string) {
  return `/v1/sites/${encodeURIComponent(siteID)}/templates`;
}

function templatePath(siteID: string, templateID: string) {
  return `${templatesPath(siteID)}/${encodeURIComponent(templateID)}`;
}

/** GET /api/v1/sites/{siteID}/templates */
export function fetchPageTemplates(
  siteID: string,
  page: number,
  pageSize: number = TEMPLATES_PAGE_SIZE,
): Promise<PageTemplateList> {
  const offset = Math.max(0, page - 1) * pageSize;

  return apiRequest<PageTemplateList>(
    `${templatesPath(siteID)}?limit=${pageSize}&offset=${offset}`,
  );
}

/** GET /api/v1/sites/{siteID}/templates/{templateID} */
export function fetchPageTemplate(
  siteID: string,
  templateID: string,
): Promise<PageTemplate> {
  return apiRequest<PageTemplate>(templatePath(siteID, templateID));
}

/** POST /api/v1/sites/{siteID}/templates */
export function createPageTemplate(
  siteID: string,
  input: CreatePageTemplateRequest,
): Promise<PageTemplate> {
  return apiRequest<PageTemplate>(templatesPath(siteID), {
    method: "POST",
    body: JSON.stringify(input),
  });
}

/** PUT /api/v1/sites/{siteID}/templates/{templateID} */
export function updatePageTemplate(
  siteID: string,
  templateID: string,
  input: UpdatePageTemplateRequest,
): Promise<PageTemplate> {
  return apiRequest<PageTemplate>(templatePath(siteID, templateID), {
    method: "PUT",
    body: JSON.stringify(input),
  });
}

/** DELETE /api/v1/sites/{siteID}/templates/{templateID} */
export function deletePageTemplate(
  siteID: string,
  templateID: string,
): Promise<void> {
  return apiRequest<void>(templatePath(siteID, templateID), { method: "DELETE" });
}

/** GET /api/v1/sites/{siteID}/templates/{templateID}/versions */
export function fetchPageTemplateVersions(
  siteID: string,
  templateID: string,
  page: number,
  pageSize: number = TEMPLATE_VERSIONS_PAGE_SIZE,
): Promise<PageTemplateVersionList> {
  const offset = Math.max(0, page - 1) * pageSize;

  return apiRequest<PageTemplateVersionList>(
    `${templatePath(siteID, templateID)}/versions?limit=${pageSize}&offset=${offset}`,
  );
}

/** GET /api/v1/sites/{siteID}/templates/{templateID}/versions/{versionID} */
export function fetchPageTemplateVersion(
  siteID: string,
  templateID: string,
  versionID: string,
): Promise<PageTemplateVersion> {
  return apiRequest<PageTemplateVersion>(
    `${templatePath(siteID, templateID)}/versions/${encodeURIComponent(versionID)}`,
  );
}

/** PUT /api/v1/sites/{siteID}/templates/{templateID}/current-version */
export function setPageTemplateCurrentVersion(
  siteID: string,
  templateID: string,
  versionID: string,
): Promise<PageTemplate> {
  return apiRequest<PageTemplate>(
    `${templatePath(siteID, templateID)}/current-version`,
    {
      method: "PUT",
      body: JSON.stringify({ version_id: versionID }),
    },
  );
}

/** GET /api/v1/sites/{siteID}/templates/{templateID}/usages */
export function fetchPageTemplateUsages(
  siteID: string,
  templateID: string,
  page: number,
  pageSize: number = TEMPLATES_PAGE_SIZE,
): Promise<PageTemplateUsageList> {
  const offset = Math.max(0, page - 1) * pageSize;

  return apiRequest<PageTemplateUsageList>(
    `${templatePath(siteID, templateID)}/usages?limit=${pageSize}&offset=${offset}`,
  );
}

/** POST /api/v1/sites/{siteID}/templates/{templateID}/rollouts */
export function createPageTemplateRollout(
  siteID: string,
  templateID: string,
  versionID: string,
): Promise<PageTemplateRollout> {
  return apiRequest<PageTemplateRollout>(
    `${templatePath(siteID, templateID)}/rollouts`,
    {
      method: "POST",
      body: JSON.stringify({ version_id: versionID }),
    },
  );
}

/** GET /api/v1/sites/{siteID}/templates/{templateID}/rollouts/{rolloutID} */
export function fetchPageTemplateRollout(
  siteID: string,
  templateID: string,
  rolloutID: string,
): Promise<PageTemplateRollout> {
  return apiRequest<PageTemplateRollout>(
    `${templatePath(siteID, templateID)}/rollouts/${encodeURIComponent(rolloutID)}`,
  );
}
