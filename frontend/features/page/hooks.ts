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
  createVersion,
  deleteDraft,
  deletePage,
  deleteVersion,
  fetchPage,
  fetchPages,
  fetchVersions,
  pageKeys,
  publishPage,
  resolveDraftConflict,
  saveDraft,
  startDraftFromVersion,
  unpublishPage,
  updatePagePath,
} from "./api";
import type {
  CreatePageRequest,
  CreateVersionRequest,
  PageDetail,
  ResolveDraftConflictRequest,
  SaveDraftRequest,
  StartDraftFromVersionRequest,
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

/** One page with the caller's draft and the published version. */
export function usePage(siteID: string, pageID: string | null) {
  return useQuery({
    queryKey: pageKeys.detail(siteID, pageID ?? ""),
    queryFn: () => fetchPage(siteID, pageID as string),
    enabled: pageID !== null,
    staleTime: 0,
  });
}

/** The versions of a page, newest first. */
export function usePageVersions(siteID: string, pageID: string) {
  return useQuery({
    queryKey: pageKeys.versions(siteID, pageID),
    queryFn: () => fetchVersions(siteID, pageID),
    staleTime: 0,
  });
}

/** Creates a page and the creator's first draft. */
export function useCreatePage(siteID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: CreatePageRequest) => createPage(siteID, input),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: pageKeys.list(siteID) });
    },
  });
}

/** Saves the caller's draft; never creates a version. */
export function useSaveDraft(siteID: string, pageID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: SaveDraftRequest) => saveDraft(siteID, pageID, input),
    onSuccess: (draft) => {
      queryClient.setQueryData<PageDetail>(
        pageKeys.detail(siteID, pageID),
        (current) => (current ? { ...current, draft } : current),
      );
      void queryClient.invalidateQueries({ queryKey: pageKeys.list(siteID) });
    },
  });
}

/** Discards the caller's draft. */
export function useDeleteDraft(siteID: string, pageID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: () => deleteDraft(siteID, pageID),
    onSuccess: () => {
      queryClient.setQueryData<PageDetail>(
        pageKeys.detail(siteID, pageID),
        (current) => (current ? { ...current, draft: undefined } : current),
      );
      void queryClient.invalidateQueries({ queryKey: pageKeys.list(siteID) });
    },
  });
}

/** Replaces the caller's draft with a version. */
export function useStartDraftFromVersion(siteID: string, pageID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: StartDraftFromVersionRequest) =>
      startDraftFromVersion(siteID, pageID, input),
    onSuccess: (draft) => {
      queryClient.setQueryData<PageDetail>(
        pageKeys.detail(siteID, pageID),
        (current) => (current ? { ...current, draft } : current),
      );
      void queryClient.invalidateQueries({ queryKey: pageKeys.list(siteID) });
    },
  });
}

/** Keeps the server draft and local content as versions, then keeps editing. */
export function useResolveDraftConflict(siteID: string, pageID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: ResolveDraftConflictRequest) =>
      resolveDraftConflict(siteID, pageID, input),
    onSuccess: (resolution) => {
      queryClient.setQueryData<PageDetail>(
        pageKeys.detail(siteID, pageID),
        (current) => (current ? { ...current, draft: resolution.draft } : current),
      );
      void queryClient.invalidateQueries({
        queryKey: pageKeys.versions(siteID, pageID),
      });
      void queryClient.invalidateQueries({ queryKey: pageKeys.list(siteID) });
    },
  });
}

/** Snapshots the caller's draft as a version. */
export function useCreateVersion(siteID: string, pageID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: CreateVersionRequest) =>
      createVersion(siteID, pageID, input),
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: pageKeys.versions(siteID, pageID),
      });
    },
  });
}

/** Deletes a version; published versions require confirmation. */
export function useDeleteVersion(siteID: string, pageID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ versionID, confirm }: { versionID: string; confirm: boolean }) =>
      deleteVersion(siteID, pageID, versionID, confirm),
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: pageKeys.versions(siteID, pageID),
      });
      void queryClient.invalidateQueries({
        queryKey: pageKeys.detail(siteID, pageID),
      });
    },
  });
}

/** Publishes the draft or an explicit version. */
export function usePublishPage(siteID: string, pageID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (versionID?: string) => publishPage(siteID, pageID, versionID),
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: pageKeys.detail(siteID, pageID),
      });
      void queryClient.invalidateQueries({
        queryKey: pageKeys.versions(siteID, pageID),
      });
      void queryClient.invalidateQueries({ queryKey: pageKeys.list(siteID) });
    },
  });
}

/** Hides the page by clearing the published pointer. */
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

/** Creates a short-lived preview link for the draft or one version. */
export function useCreatePreview(siteID: string, pageID: string) {
  return useMutation({
    mutationFn: (versionID?: string) =>
      createPagePreview(siteID, pageID, versionID),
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
        queryKey: pageKeys.versions(siteID, pageID),
      });
      void queryClient.invalidateQueries({ queryKey: pageKeys.list(siteID) });
    },
  });
}
