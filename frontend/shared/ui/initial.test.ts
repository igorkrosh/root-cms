import { expect, test } from "vitest";

import { initial } from "./initial";

test("takes the first letter of the email", () => {
  expect(initial("admin@root-cms.localhost")).toBe("A");
  expect(initial("  jane@example.com")).toBe("J");
});

test("falls back for an empty email", () => {
  expect(initial("")).toBe("?");
});
