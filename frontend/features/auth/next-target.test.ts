import { expect, test } from "vitest";

import { safeNextTarget } from "./next-target";

test("keeps same-origin paths and their query", () => {
  expect(safeNextTarget("/sites?page=2")).toBe("/sites?page=2");
  expect(safeNextTarget("/")).toBe("/");
});

test("rejects anything that leaves the admin", () => {
  expect(safeNextTarget(null)).toBe("/");
  expect(safeNextTarget("")).toBe("/");
  expect(safeNextTarget("https://evil.example/")).toBe("/");
  expect(safeNextTarget("//evil.example/")).toBe("/");
  expect(safeNextTarget("javascript:alert(1)")).toBe("/");
});
