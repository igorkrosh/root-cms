"use client";

import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";

import {
  PAGE_SIZE,
  createPage,
  createPagePreview,
  deletePage,
  fetchPage,
  fetchPages,
  fetchRevisions,
  pageKeys,
  publishPage,
  saveRevision,
  unpublishPage,
  updatePagePath,
} from "./api";
import type {
  CreatePageRequest,
  SavePageRevisionRequest,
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

/** One page with its draft; the request only runs with both ids. */
export function usePage(siteID: string, pageID: string | null) {
  return useQuery({
    queryKey: pageKeys.detail(siteID, pageID ?? ""),
    queryFn: () => fetchPage(siteID, pageID as string),
    enabled: pageID !== null,
    staleTime: 0,
  });
}

/** The revisions of a page, newest first. */
export function usePageRevisions(siteID: string, pageID: string) {
  return useQuery({
    queryKey: pageKeys.revisions(siteID, pageID),
    queryFn: () => fetchRevisions(siteID, pageID),
    staleTime: 0,
  });
}

/** Creates a page and its first draft. */
export function useCreatePage(siteID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: CreatePageRequest) => createPage(siteID, input),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: pageKeys.list(siteID) });
    },
  });
}

/** Saves a new draft revision and refreshes the page and history. */
export function useSaveRevision(siteID: string, pageID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: SavePageRevisionRequest) =>
      saveRevision(siteID, pageID, input),
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: pageKeys.detail(siteID, pageID),
      });
      void queryClient.invalidateQueries({
        queryKey: pageKeys.revisions(siteID, pageID),
      });
      void queryClient.invalidateQueries({ queryKey: pageKeys.list(siteID) });
    },
  });
}

/** Publishes the draft or an older revision. */
export function usePublishPage(siteID: string, pageID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (revisionID?: string) => publishPage(siteID, pageID, revisionID),
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: pageKeys.detail(siteID, pageID),
      });
      void queryClient.invalidateQueries({
        queryKey: pageKeys.revisions(siteID, pageID),
      });
      void queryClient.invalidateQueries({ queryKey: pageKeys.list(siteID) });
    },
  });
}

/** Creates a short-lived preview link for the draft or one revision. */
export function useCreatePreview(siteID: string, pageID: string) {
  return useMutation({
    mutationFn: (revisionID?: string) =>
      createPagePreview(siteID, pageID, revisionID),
  });
}

/** Hides a page by clearing the published pointer; the history stays. */
export function useUnpublishPage(siteID: string, pageID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: () => unpublishPage(siteID, pageID),
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: pageKeys.detail(siteID, pageID),
      });
      void queryClient.invalidateQueries({ queryKey: pageKeys.list(siteID) });
    },
  });
}

/** Changes the public path of a page. */
export function useUpdatePagePath(siteID: string, pageID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: UpdatePageRequest) =>
      updatePagePath(siteID, pageID, input),
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: pageKeys.detail(siteID, pageID),
      });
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
        queryKey: pageKeys.revisions(siteID, pageID),
      });
      void queryClient.invalidateQueries({ queryKey: pageKeys.list(siteID) });
    },
  });
}
