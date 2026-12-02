import { expect, test } from "vitest";

import { breadcrumbsFor } from "./breadcrumbs";

test("the dashboard is a single current crumb", () => {
  expect(breadcrumbsFor("/")).toEqual([{ label: "Dashboard" }]);
  expect(breadcrumbsFor("/")).toEqual([{ label: "Dashboard" }]);
});

test("known routes use their label", () => {
  expect(breadcrumbsFor("/profile")).toEqual([{ label: "Profile" }]);
  expect(breadcrumbsFor("/profile/")).toEqual([{ label: "Profile" }]);
});

test("unknown nested paths are humanized and linked", () => {
  expect(breadcrumbsFor("/sites/42/page-list/")).toEqual([
    { label: "Sites", href: "/sites" },
    { label: "42", href: "/sites/42" },
    { label: "Page list" },
  ]);
});
