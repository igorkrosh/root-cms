import { describe, expect, it } from "vitest";

import { cloneProps, fieldLabel, resolveSchema, type JSONSchema } from "./model";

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
