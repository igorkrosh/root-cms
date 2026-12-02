import { expect, test } from "vitest";

import { isActivePath } from "./nav";

test("the root matches only itself", () => {
  expect(isActivePath("/", "/")).toBe(true);
  expect(isActivePath("/sites", "/")).toBe(false);
});

test("other routes match their children", () => {
  expect(isActivePath("/sites", "/sites")).toBe(true);
  expect(isActivePath("/sites/42", "/sites")).toBe(true);
  expect(isActivePath("/sites-archive", "/sites")).toBe(false);
});
