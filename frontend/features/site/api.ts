import { apiRequest } from "@/shared/api/client";

import type {
  AddDomainRequest,
  CreateSiteRequest,
  Domain,
  DomainList,
  Site,
  SiteList,
  UpdateSiteRequest,
} from "./model";

export const siteKeys = {
  all: ["sites"] as const,
  list: () => [...siteKeys.all, "list"] as const,
  detail: (id: string) => [...siteKeys.all, "detail", id] as const,
  domains: (id: string) => [...siteKeys.all, "domains", id] as const,
};

/** GET /api/v1/sites */
export function fetchSites(): Promise<SiteList> {
  return apiRequest<SiteList>("/v1/sites");
}

/** GET /api/v1/sites/{siteID} */
export function fetchSite(id: string): Promise<Site> {
  return apiRequest<Site>(`/v1/sites/${encodeURIComponent(id)}`);
}

/** POST /api/v1/sites */
export function createSite(input: CreateSiteRequest): Promise<Site> {
  return apiRequest<Site>("/v1/sites", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

/** PATCH /api/v1/sites/{siteID} */
export function renameSite(
  id: string,
  input: UpdateSiteRequest,
): Promise<Site> {
  return apiRequest<Site>(`/v1/sites/${encodeURIComponent(id)}`, {
    method: "PATCH",
    body: JSON.stringify(input),
  });
}

/** DELETE /api/v1/sites/{siteID} */
export function deleteSite(id: string): Promise<void> {
  return apiRequest<void>(`/v1/sites/${encodeURIComponent(id)}`, {
    method: "DELETE",
  });
}

/** GET /api/v1/sites/{siteID}/domains */
export function fetchDomains(id: string): Promise<DomainList> {
  return apiRequest<DomainList>(`/v1/sites/${encodeURIComponent(id)}/domains`);
}

/** POST /api/v1/sites/{siteID}/domains */
export function addDomain(id: string, input: AddDomainRequest): Promise<Domain> {
  return apiRequest<Domain>(`/v1/sites/${encodeURIComponent(id)}/domains`, {
    method: "POST",
    body: JSON.stringify(input),
  });
}

/** DELETE /api/v1/sites/{siteID}/domains/{host} */
export function removeDomain(id: string, host: string): Promise<void> {
  return apiRequest<void>(
    `/v1/sites/${encodeURIComponent(id)}/domains/${encodeURIComponent(host)}`,
    { method: "DELETE" },
  );
}
