import { apiRequest } from "@/shared/api/client";

import type { CreateSiteRequest, Site, SiteList } from "./model";

export const siteKeys = {
  all: ["sites"] as const,
  list: () => [...siteKeys.all, "list"] as const,
  detail: (id: string) => [...siteKeys.all, "detail", id] as const,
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
