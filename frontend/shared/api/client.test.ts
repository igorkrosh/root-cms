import { afterEach, expect, test, vi } from "vitest";

import { ApiError, apiRequest } from "./client";

afterEach(() => {
  vi.unstubAllGlobals();
});

function respondWith(body: unknown, status: number) {
  vi.stubGlobal(
    "fetch",
    vi.fn(async () => Response.json(body, { status })),
  );
}

test("throws ApiError with the contract's code, message and pointer", async () => {
  respondWith(
    {
      code: "invalid_credentials",
      message: "wrong email or password",
      pointer: "/email",
    },
    401,
  );

  const error: unknown = await apiRequest("/auth/login", {
    method: "POST",
  }).catch((cause: unknown) => cause);

  expect(error).toBeInstanceOf(ApiError);
  if (!(error instanceof ApiError)) {
    return;
  }
  expect(error.status).toBe(401);
  expect(error.code).toBe("invalid_credentials");
  expect(error.message).toBe("wrong email or password");
  expect(error.pointer).toBe("/email");
});

test("keeps a machine code for a non-JSON failure", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn(async () => new Response("Service unavailable", { status: 503 })),
  );

  const error: unknown = await apiRequest("/auth/me").catch(
    (cause: unknown) => cause,
  );

  expect(error).toBeInstanceOf(ApiError);
  if (!(error instanceof ApiError)) {
    return;
  }
  expect(error.status).toBe(503);
  expect(error.code).toBe("http_503");
});

test("sends the session cookie and returns undefined on 204", async () => {
  const fetchMock = vi.fn(async () => new Response(null, { status: 204 }));
  vi.stubGlobal("fetch", fetchMock);

  await expect(apiRequest("/auth/logout", { method: "POST" })).resolves.toBeUndefined();
  expect(fetchMock).toHaveBeenCalledWith(
    "/api/auth/logout",
    expect.objectContaining({ credentials: "include", method: "POST" }),
  );
});
