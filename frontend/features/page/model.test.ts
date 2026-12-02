import { describe, expect, it } from "vitest";

import {
  editorStateFromRevision,
  pageIDFromPath,
  pageNumbers,
  sameContent,
  type PageRevision,
} from "./model";

const revision: PageRevision = {
  id: "rev-1",
  page_id: "page-1",
  title: "About",
  seo: { title: "About us", description: "What we do" },
  blocks: [{ id: "b1", type: "hero", props: { heading: "Hi" } }],
  actor_kind: "human",
  message: "first",
  created_at: "2026-01-01T00:00:00Z",
};

describe("pageIDFromPath", () => {
  it("reads the page id from the editor route", () => {
    expect(pageIDFromPath("/sites/site-1/pages/page-1")).toBe("page-1");
  });

  it("ignores the page list and other routes", () => {
    expect(pageIDFromPath("/sites/site-1/pages")).toBeNull();
    expect(pageIDFromPath("/sites/site-1")).toBeNull();
  });
});

describe("pageNumbers", () => {
  it("lists every page when there are few", () => {
    expect(pageNumbers(2, 5)).toEqual([1, 2, 3, 4, 5]);
  });

  it("adds ellipses around the current page", () => {
    expect(pageNumbers(5, 12)).toEqual([1, "ellipsis", 4, 5, 6, "ellipsis", 12]);
  });

  it("keeps the first page without a leading ellipsis", () => {
    expect(pageNumbers(1, 12)).toEqual([1, 2, "ellipsis", 12]);
  });

  it("keeps the last page without a trailing ellipsis", () => {
    expect(pageNumbers(12, 12)).toEqual([1, "ellipsis", 11, 12]);
  });
});

describe("editorStateFromRevision", () => {
  it("clones the blocks so edits stay local", () => {
    const state = editorStateFromRevision(revision);

    state.blocks[0].props.heading = "Changed";

    expect(revision.blocks[0].props.heading).toBe("Hi");
  });
});

describe("sameContent", () => {
  it("ignores the revision note", () => {
    const left = editorStateFromRevision(revision);
    const right = { ...left, message: "different" };

    expect(sameContent(left, right)).toBe(true);
  });

  it("detects a changed block", () => {
    const left = editorStateFromRevision(revision);
    const right = editorStateFromRevision(revision);
    right.blocks[0].props.heading = "Changed";

    expect(sameContent(left, right)).toBe(false);
  });
});
