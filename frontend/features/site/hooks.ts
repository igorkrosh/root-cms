"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { addDomain, createSite, fetchDomains, fetchSite, fetchSites, removeDomain, renameSite, deleteSite, siteKeys } from "./api";
import type {
  AddDomainRequest,
  CreateSiteRequest,
  UpdateSiteRequest,
} from "./model";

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

/** Renames a site and refreshes the list. */
export function useRenameSite(id: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: UpdateSiteRequest) => renameSite(id, input),
    onSuccess: (site) => {
      queryClient.setQueryData(siteKeys.detail(id), site);
      void queryClient.invalidateQueries({ queryKey: siteKeys.list() });
    },
  });
}

/** Deletes a site and drops every cached answer about it. */
export function useDeleteSite(id: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: () => deleteSite(id),
    onSuccess: () => {
      queryClient.removeQueries({ queryKey: siteKeys.detail(id) });
      queryClient.removeQueries({ queryKey: siteKeys.domains(id) });
      void queryClient.invalidateQueries({ queryKey: siteKeys.list() });
    },
  });
}

/** The domains of a site. */
export function useSiteDomains(id: string) {
  return useQuery({
    queryKey: siteKeys.domains(id),
    queryFn: () => fetchDomains(id),
    staleTime: 60_000,
  });
}

/** Adds a domain; the primary host may not change, so both answers refresh. */
export function useAddDomain(id: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: AddDomainRequest) => addDomain(id, input),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: siteKeys.detail(id) });
      void queryClient.invalidateQueries({ queryKey: siteKeys.domains(id) });
    },
  });
}

/** Removes a domain; the primary may move to the next oldest one. */
export function useRemoveDomain(id: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (host: string) => removeDomain(id, host),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: siteKeys.detail(id) });
      void queryClient.invalidateQueries({ queryKey: siteKeys.domains(id) });
    },
  });
}
