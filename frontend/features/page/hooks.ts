"use client";

import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";

import {
  PAGE_SIZE,
  VERSIONS_PAGE_SIZE,
  createPage,
  createPagePreview,
  createVersion,
  deletePage,
  deleteVersion,
  fetchPage,
  fetchPages,
  fetchVersion,
  fetchVersions,
  hidePage,
  pageKeys,
  publishPage,
  saveVersion,
  updatePagePath,
} from "./api";
import type {
  CreatePageRequest,
  CreateVersionRequest,
  SaveVersionRequest,
  UpdatePageRequest,
} from "./model";

/** One page of the site's pages; the previous page stays visible while loading. */
export function usePages(siteID: string, page: number, pageSize: number = PAGE_SIZE) {
  return useQuery({
    queryKey: pageKeys.listPage(siteID, page, pageSize),
    queryFn: () => fetchPages(siteID, page, pageSize),
    placeholderData: keepPreviousData,
    staleTime: 30_000,
  });
}

/** One page with the version it rolls out. */
export function usePage(siteID: string, pageID: string | null) {
  return useQuery({
    queryKey: pageKeys.detail(siteID, pageID ?? ""),
    queryFn: () => fetchPage(siteID, pageID as string),
    enabled: pageID !== null,
    staleTime: 0,
  });
}

/** One page of versions, most recently updated first. */
export function usePageVersions(
  siteID: string,
  pageID: string,
  page: number,
  pageSize: number = VERSIONS_PAGE_SIZE,
) {
  return useQuery({
    queryKey: pageKeys.versionsPage(siteID, pageID, page, pageSize),
    queryFn: () => fetchVersions(siteID, pageID, page, pageSize),
    placeholderData: keepPreviousData,
    staleTime: 0,
  });
}

/** One explicit version, independent of the table's current page. */
export function useVersion(
  siteID: string,
  pageID: string,
  versionID: string | null,
) {
  return useQuery({
    queryKey: pageKeys.version(siteID, pageID, versionID ?? ""),
    queryFn: () => fetchVersion(siteID, pageID, versionID as string),
    enabled: versionID !== null,
    staleTime: 0,
  });
}

/** Creates a draft page with its first version. */
export function useCreatePage(siteID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: CreatePageRequest) => createPage(siteID, input),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: pageKeys.list(siteID) });
    },
  });
}

/** Saves one version in place. */
export function useSaveVersion(siteID: string, pageID: string, versionID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: SaveVersionRequest) =>
      saveVersion(siteID, pageID, versionID, input),
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: pageKeys.versions(siteID, pageID),
      });
      void queryClient.invalidateQueries({ queryKey: pageKeys.detail(siteID, pageID) });
      void queryClient.invalidateQueries({ queryKey: pageKeys.list(siteID) });
    },
  });
}

/** Creates a blank version or forks an existing one. */
export function useCreateVersion(siteID: string, pageID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: CreateVersionRequest) => createVersion(siteID, pageID, input),
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: pageKeys.versions(siteID, pageID),
      });
      void queryClient.invalidateQueries({ queryKey: pageKeys.list(siteID) });
    },
  });
}

/** Deletes a version unless the page selects it. */
export function useDeleteVersion(siteID: string, pageID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (versionID: string) => deleteVersion(siteID, pageID, versionID),
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: pageKeys.versions(siteID, pageID),
      });
      void queryClient.invalidateQueries({ queryKey: pageKeys.detail(siteID, pageID) });
      void queryClient.invalidateQueries({ queryKey: pageKeys.list(siteID) });
    },
  });
}

/** Rolls out one version. */
export function usePublishPage(siteID: string, pageID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (versionID: string) => publishPage(siteID, pageID, versionID),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: pageKeys.detail(siteID, pageID) });
      void queryClient.invalidateQueries({
        queryKey: pageKeys.versions(siteID, pageID),
      });
      void queryClient.invalidateQueries({ queryKey: pageKeys.list(siteID) });
    },
  });
}

/** Hides the page and keeps the selected version. */
export function useHidePage(siteID: string, pageID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: () => hidePage(siteID, pageID),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: pageKeys.detail(siteID, pageID) });
      void queryClient.invalidateQueries({ queryKey: pageKeys.list(siteID) });
    },
  });
}

/** Creates a short-lived preview link for one version. */
export function useCreatePreview(siteID: string, pageID: string) {
  return useMutation({
    mutationFn: (versionID: string) => createPagePreview(siteID, pageID, versionID),
  });
}

/** Changes the public path of a page. */
export function useUpdatePagePath(siteID: string, pageID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: UpdatePageRequest) => updatePagePath(siteID, pageID, input),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: pageKeys.detail(siteID, pageID) });
      void queryClient.invalidateQueries({ queryKey: pageKeys.list(siteID) });
    },
  });
}

/** Deletes a page and drops every cached answer about it. */
export function useDeletePage(siteID: string, pageID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: () => deletePage(siteID, pageID),
    onSuccess: () => {
      queryClient.removeQueries({ queryKey: pageKeys.detail(siteID, pageID) });
      queryClient.removeQueries({
        queryKey: pageKeys.versions(siteID, pageID),
      });
      void queryClient.invalidateQueries({ queryKey: pageKeys.list(siteID) });
    },
  });
}
