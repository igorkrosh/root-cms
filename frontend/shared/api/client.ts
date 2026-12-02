const API_BASE = process.env.NEXT_PUBLIC_API_BASE ?? "/api";

/** One field problem of a failed validation. */
export type ApiErrorProblem = {
  code: string;
  message: string;
  pointer: string;
};

/** The machine-readable error body of the API. */
export type ApiErrorBody = {
  code?: string;
  message?: string;
  pointer?: string;
  problems?: ApiErrorProblem[];
};

/** An API failure with the status and the contract's error code. */
export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly pointer?: string;
  readonly problems?: ApiErrorProblem[];

  constructor(status: number, body: ApiErrorBody) {
    super(body.message ?? `Request failed with status ${status}`);
    this.name = "ApiError";
    this.status = status;
    this.code = body.code ?? `http_${status}`;
    this.pointer = body.pointer;
    this.problems = body.problems;
  }
}

/**
 * Calls the REST API through the admin host. The session lives in an httpOnly
 * cookie, so the browser sends it and JS never sees it.
 */
export async function apiRequest<T>(
  path: string,
  init?: RequestInit,
): Promise<T> {
  const response = await fetch(`${API_BASE}${path}`, {
    ...init,
    credentials: "include",
    headers: { "Content-Type": "application/json", ...init?.headers },
  });

  if (response.status === 204) {
    return undefined as T;
  }

  if (!response.ok) {
    let body: ApiErrorBody = {};
    try {
      body = (await response.json()) as ApiErrorBody;
    } catch {
      // Not every failure comes from the API (Caddy answers 502-504 itself).
    }
    throw new ApiError(response.status, body);
  }

  return (await response.json()) as T;
}
