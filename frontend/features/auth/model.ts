import type { components } from "@/shared/api/types.gen";

/** A user of the admin panel. */
export type User = components["schemas"]["User"];

/** The current session: the user and the permissions read from the API. */
export type Session = components["schemas"]["Session"];

/** Credentials posted to the login endpoint. */
export type LoginRequest = components["schemas"]["LoginRequest"];

/** The permission that allows entering the admin panel. */
export const PERMISSION_ADMIN_ACCESS = "admin:access";
