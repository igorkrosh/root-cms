"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { fetchSession, login, logout, sessionQueryKey } from "./api";
import type { LoginRequest } from "./model";

/** The session of the current browser; 401 means "not signed in". */
export function useSession() {
  return useQuery({
    queryKey: sessionQueryKey,
    queryFn: fetchSession,
    staleTime: 60_000,
  });
}

/** Signs in and seeds the session cache with the answer. */
export function useLogin() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (credentials: LoginRequest) => login(credentials),
    onSuccess: (session) => queryClient.setQueryData(sessionQueryKey, session),
  });
}

/** Signs out and drops every cached answer of the previous user. */
export function useLogout() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: logout,
    onSuccess: () => queryClient.clear(),
  });
}
