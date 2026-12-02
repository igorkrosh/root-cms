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

test("labels replace a dynamic segment with a name", () => {
  expect(breadcrumbsFor("/sites/42", { "/sites/42": "Site A" })).toEqual([
    { label: "Sites", href: "/sites" },
    { label: "Site A" },
  ]);
});

test("labels keep deeper routes readable", () => {
  expect(
    breadcrumbsFor("/sites/42/pages", { "/sites/42": "Site A" }),
  ).toEqual([
    { label: "Sites", href: "/sites" },
    { label: "Site A", href: "/sites/42" },
    { label: "Pages" },
  ]);
});

test("a missing label falls back to the humanized segment", () => {
  expect(breadcrumbsFor("/sites/42", { "/other": "X" })).toEqual([
    { label: "Sites", href: "/sites" },
    { label: "42" },
  ]);
});
