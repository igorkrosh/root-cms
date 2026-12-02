"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { createSite, fetchSite, fetchSites, siteKeys } from "./api";
import type { CreateSiteRequest } from "./model";

/** The sites the session can access. */
export function useSites() {
  return useQuery({
    queryKey: siteKeys.list(),
    queryFn: fetchSites,
    staleTime: 60_000,
  });
}

/** One site by id; the request only runs with an id. */
export function useSite(id: string | null) {
  return useQuery({
    queryKey: siteKeys.detail(id ?? ""),
    queryFn: () => fetchSite(id as string),
    enabled: id !== null,
    staleTime: 60_000,
  });
}

/** Creates a site and refreshes the list. */
export function useCreateSite() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: CreateSiteRequest) => createSite(input),
    onSuccess: (site) => {
      queryClient.setQueryData(siteKeys.detail(site.id), site);
      void queryClient.invalidateQueries({ queryKey: siteKeys.all });
    },
  });
}
