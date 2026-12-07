"use client";

import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import {
  TEMPLATES_PAGE_SIZE,
  TEMPLATE_VERSIONS_PAGE_SIZE,
  contentKeys,
  createPageTemplate,
  createPageTemplateRollout,
  deletePageTemplate,
  fetchComponents,
  fetchPageTemplate,
  fetchPageTemplateRollout,
  fetchPageTemplateUsages,
  fetchPageTemplateVersion,
  fetchPageTemplateVersions,
  fetchPageTemplates,
  setPageTemplateCurrentVersion,
  updatePageTemplate,
} from "./api";
import type {
  CreatePageTemplateRequest,
  UpdatePageTemplateRequest,
} from "./model";

/** The block types and their schemas; they change only with a deploy. */
export function useComponents() {
  return useQuery({
    queryKey: contentKeys.components(),
    queryFn: fetchComponents,
    staleTime: Infinity,
  });
}

/** The page templates of a site; the previous page stays visible while loading. */
export function usePageTemplates(
  siteID: string,
  page: number = 1,
  pageSize: number = TEMPLATES_PAGE_SIZE,
) {
  return useQuery({
    queryKey: contentKeys.templatesPage(siteID, page, pageSize),
    queryFn: () => fetchPageTemplates(siteID, page, pageSize),
    placeholderData: keepPreviousData,
  });
}

/** One page template with its current and removed slots. */
export function usePageTemplate(siteID: string, templateID: string) {
  return useQuery({
    queryKey: contentKeys.template(siteID, templateID),
    queryFn: () => fetchPageTemplate(siteID, templateID),
  });
}

/** The pages bound to the template. */
export function usePageTemplateUsages(
  siteID: string,
  templateID: string,
  page: number = 1,
  pageSize: number = TEMPLATES_PAGE_SIZE,
) {
  return useQuery({
    queryKey: contentKeys.usages(siteID, templateID, page, pageSize),
    queryFn: () => fetchPageTemplateUsages(siteID, templateID, page, pageSize),
    placeholderData: keepPreviousData,
  });
}

/** Creates a page template and its first version. */
export function useCreatePageTemplate(siteID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: CreatePageTemplateRequest) =>
      createPageTemplate(siteID, input),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: contentKeys.templates(siteID) });
    },
  });
}

/** Appends an immutable version and moves the current pointer. */
export function useUpdatePageTemplate(siteID: string, templateID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: UpdatePageTemplateRequest) =>
      updatePageTemplate(siteID, templateID, input),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: contentKeys.templates(siteID) });
      void queryClient.invalidateQueries({
        queryKey: contentKeys.template(siteID, templateID),
      });
      void queryClient.invalidateQueries({
        queryKey: contentKeys.versions(siteID, templateID),
      });
    },
  });
}

/** Deletes a page template; the API refuses while a page is bound to it. */
export function useDeletePageTemplate(siteID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (templateID: string) => deletePageTemplate(siteID, templateID),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: contentKeys.templates(siteID) });
    },
  });
}

/** The immutable versions of a template, newest first. */
export function usePageTemplateVersions(
  siteID: string,
  templateID: string,
  page: number = 1,
  pageSize: number = TEMPLATE_VERSIONS_PAGE_SIZE,
) {
  return useQuery({
    queryKey: contentKeys.versionsPage(siteID, templateID, page, pageSize),
    queryFn: () => fetchPageTemplateVersions(siteID, templateID, page, pageSize),
    placeholderData: keepPreviousData,
  });
}

/** One template version with its slots. */
export function usePageTemplateVersion(
  siteID: string,
  templateID: string,
  versionID: string | null,
) {
  return useQuery({
    queryKey: contentKeys.version(siteID, templateID, versionID ?? ""),
    queryFn: () => fetchPageTemplateVersion(siteID, templateID, versionID ?? ""),
    enabled: versionID !== null,
  });
}

/** Moves the current pointer to an existing immutable version. */
export function useSetPageTemplateCurrentVersion(siteID: string, templateID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (versionID: string) =>
      setPageTemplateCurrentVersion(siteID, templateID, versionID),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: contentKeys.templates(siteID) });
      void queryClient.invalidateQueries({
        queryKey: contentKeys.template(siteID, templateID),
      });
      void queryClient.invalidateQueries({
        queryKey: contentKeys.versions(siteID, templateID),
      });
    },
  });
}

/** Queues the background roll-out of every bound page. */
export function useCreatePageTemplateRollout(siteID: string, templateID: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (versionID: string) =>
      createPageTemplateRollout(siteID, templateID, versionID),
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: contentKeys.template(siteID, templateID),
      });
    },
  });
}

/** Polls a roll-out while it is queued or running. */
export function usePageTemplateRollout(
  siteID: string,
  templateID: string,
  rolloutID: string | null,
) {
  return useQuery({
    queryKey: contentKeys.rollout(siteID, templateID, rolloutID ?? ""),
    queryFn: () => fetchPageTemplateRollout(siteID, templateID, rolloutID ?? ""),
    enabled: rolloutID !== null,
    refetchInterval: (query) => {
      const status = query.state.data?.status;
      return status === "queued" || status === "running" ? 1000 : false;
    },
  });
}
