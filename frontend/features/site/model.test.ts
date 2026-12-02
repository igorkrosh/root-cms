import { expect, test } from "vitest";

import { siteIDFromPath } from "./model";

test("reads the site id from a site route", () => {
  expect(siteIDFromPath("/sites/42")).toBe("42");
  expect(siteIDFromPath("/sites/42/")).toBe("42");
  expect(siteIDFromPath("/sites/42/pages")).toBe("42");
});

test("no site id outside a site route", () => {
  expect(siteIDFromPath("/")).toBeNull();
  expect(siteIDFromPath("/sites")).toBeNull();
  expect(siteIDFromPath("/sites/")).toBeNull();
  expect(siteIDFromPath("/profile")).toBeNull();
});
