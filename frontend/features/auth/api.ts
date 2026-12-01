import { apiRequest } from "@/shared/api/client";

import type { LoginRequest, Session } from "./model";

export const sessionQueryKey = ["auth", "session"] as const;

/** GET /api/auth/me */
export function fetchSession(): Promise<Session> {
  return apiRequest<Session>("/auth/me");
}

/** POST /api/auth/login */
export function login(credentials: LoginRequest): Promise<Session> {
  return apiRequest<Session>("/auth/login", {
    method: "POST",
    body: JSON.stringify(credentials),
  });
}

/** POST /api/auth/logout */
export function logout(): Promise<void> {
  return apiRequest<void>("/auth/logout", { method: "POST" });
}
