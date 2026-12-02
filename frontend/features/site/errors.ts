import { ApiError } from "@/shared/api/client";

/** A human message for a failed site operation, keyed by the API's error code. */
export function siteErrorMessage(error: unknown, fallback: string): string {
  if (!(error instanceof ApiError)) {
    return fallback;
  }

  switch (error.code) {
    case "host_taken":
      return "This domain already belongs to a site.";
    case "last_domain":
      return "A site must keep at least one domain.";
    case "forbidden":
      return "You do not have permission to manage sites.";
    case "invalid_request":
      return error.message;
    default:
      return error.message;
  }
}
