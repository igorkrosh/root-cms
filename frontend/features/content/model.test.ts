import { describe, expect, it } from "vitest";

import {
  cloneProps,
  diffTemplates,
  fieldLabel,
  resolveSchema,
  type JSONSchema,
  type PageTemplateVersion,
} from "./model";

const schema: JSONSchema = {
  $defs: {
    Props: {
      type: "object",
      properties: {
        heading: { type: "string", title: "Heading" },
      },
    },
  },
  $ref: "#/$defs/Props",
};

describe("resolveSchema", () => {
  it("follows a local definition", () => {
    expect(resolveSchema(schema, schema)).toBe(schema.$defs?.Props);
  });

  it("returns the node when there is no reference", () => {
    const node: JSONSchema = { type: "string" };
    expect(resolveSchema(schema, node)).toBe(node);
  });

  it("returns the node for an unknown reference", () => {
    const node: JSONSchema = { $ref: "#/$defs/Missing" };
    expect(resolveSchema(schema, node)).toBe(node);
  });
});

describe("fieldLabel", () => {
  it("prefers the schema title", () => {
    expect(fieldLabel("heading", { title: "Heading" })).toBe("Heading");
  });

  it("humanizes the property name", () => {
    expect(fieldLabel("cover_image", {})).toBe("Cover image");
  });
});

describe("cloneProps", () => {
  it("does not share nested objects", () => {
    const original = { nested: { value: 1 } };
    const copy = cloneProps(original);

    copy.nested = { value: 2 };

    expect(original.nested.value).toBe(1);
  });
});

describe("diffTemplates", () => {
  const current = {
    layout: "base",
    blocks: [
      { slot_id: "intro", type: "hero", label: "Intro" },
      { slot_id: "body", type: "rich_text", label: "Body" },
    ],
  };
  const selected: PageTemplateVersion = {
    id: "version-2",
    template_id: "template-1",
    name: "Selected",
    layout: "article",
    blocks: [
      { slot_id: "body", type: "hero", label: "Lead" },
      { slot_id: "cta", type: "hero", label: "CTA" },
    ],
    actor_kind: "human",
    created_at: "2026-01-01T00:00:00Z",
  };

  it("reports layout, type, label, add, remove and move changes", () => {
    const diff = diffTemplates(current, selected);

    expect(diff.layout).toEqual({ from: "base", to: "article" });
    expect(diff.added.map((slot) => slot.slot_id)).toEqual(["cta"]);
    expect(diff.removed.map((slot) => slot.slot_id)).toEqual(["intro"]);
    expect(diff.typeChanged).toEqual([
      { slot: selected.blocks[0], from: "rich_text", to: "hero" },
    ]);
    expect(diff.labelChanged).toEqual([
      { slot: selected.blocks[0], from: "Body", to: "Lead" },
    ]);
    expect(diff.moved).toEqual([
      { slot: selected.blocks[0], from: 1, to: 0 },
    ]);
  });

  it("is empty for the same structure", () => {
    const diff = diffTemplates(current, {
      ...selected,
      layout: "base",
      blocks: current.blocks,
    });

    expect(diff).toEqual({
      layout: null,
      added: [],
      removed: [],
      typeChanged: [],
      labelChanged: [],
      moved: [],
    });
  });
});
