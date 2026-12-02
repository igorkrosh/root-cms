"use client";

import { useQuery } from "@tanstack/react-query";

import { contentKeys, fetchComponents } from "./api";

/** The block types and their schemas; they change only with a deploy. */
export function useComponents() {
  return useQuery({
    queryKey: contentKeys.components(),
    queryFn: fetchComponents,
    staleTime: Infinity,
  });
}
