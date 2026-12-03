import { describe, expect, it } from "vitest";

import {
  editorStateFromDraft,
  editorStateFromVersion,
  pageIDFromPath,
  pageNumbers,
  previewURL,
  sameContent,
  type PageDraft,
  type PageVersion,
} from "./model";

const draft: PageDraft = {
  id: "draft-1",
  page_id: "page-1",
  author_id: "user-1",
  base_version_id: null,
  title: "About",
  seo: { title: "About us", description: "What we do" },
  blocks: [{ id: "b1", type: "hero", props: { heading: "Hi" } }],
  version: 4,
  created_at: "2026-01-01T00:00:00Z",
  updated_at: "2026-01-01T00:00:00Z",
};

const version: PageVersion = {
  id: "version-1",
  page_id: "page-1",
  title: "About",
  seo: { title: "About us", description: "What we do" },
  blocks: [{ id: "b1", type: "hero", props: { heading: "Hi" } }],
  author_id: "user-1",
  actor_kind: "human",
  message: "first",
  published_at: null,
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

describe("editorStateFromDraft", () => {
  it("clones the blocks so edits stay local", () => {
    const state = editorStateFromDraft(draft);
    state.blocks[0].props.heading = "Changed";

    expect(draft.blocks[0].props.heading).toBe("Hi");
  });
});

describe("editorStateFromVersion", () => {
  it("copies a version into editor state", () => {
    const state = editorStateFromVersion(version);

    expect(state.title).toBe("About");
    expect(state.blocks).toHaveLength(1);
  });
});

describe("sameContent", () => {
  it("detects a changed block", () => {
    const left = editorStateFromDraft(draft);
    const right = editorStateFromDraft(draft);
    right.blocks[0].props.heading = "Changed";

    expect(sameContent(left, right)).toBe(false);
  });
});

describe("pageNumbers", () => {
  it("lists every page when there are few", () => {
    expect(pageNumbers(2, 5)).toEqual([1, 2, 3, 4, 5]);
  });

  it("adds ellipses around the current page", () => {
    expect(pageNumbers(5, 12)).toEqual([1, "ellipsis", 4, 5, 6, "ellipsis", 12]);
  });
});

describe("previewURL", () => {
  const link = {
    url: "https://site-a.localhost/_preview/token",
    path: "/_preview/token",
    expires_at: "2026-01-01T00:15:00Z",
  };

  it("uses the API URL when the host is unknown", () => {
    expect(previewURL(link)).toBe(link.url);
  });

  it("keeps the current port in development", () => {
    expect(previewURL(link, "site-a.localhost", "18443")).toBe(
      "https://site-a.localhost:18443/_preview/token",
    );
  });
});
