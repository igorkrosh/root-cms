import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";

import type { Component } from "../model";
import { BlockList } from "./BlockList";

const hero: Component = {
  type: "hero",
  title: "Hero",
  schema: {
    $defs: {
      Props: {
        type: "object",
        properties: {
          heading: { type: "string", title: "Heading" },
        },
        required: ["heading"],
      },
    },
    $ref: "#/$defs/Props",
  },
  example: { heading: "Welcome" },
};

describe("BlockList", () => {
  it("renders a form from the component schema", () => {
    const html = renderToStaticMarkup(
      <BlockList
        blocks={[{ id: "b1", type: "hero", props: { heading: "Hi" } }]}
        components={[hero]}
        onChange={() => {}}
      />,
    );

    expect(html).toContain("Hero");
    expect(html).toContain("Heading");
    expect(html).toContain('value="Hi"');
    expect(html).toContain("Block order");
    expect(html).toContain('aria-label="Move block up"');
  });

  it("uses a custom label and keeps the component title", () => {
    const html = renderToStaticMarkup(
      <BlockList
        blocks={[{ id: "b1", type: "hero", label: "Intro", props: { heading: "Hi" } }]}
        components={[hero]}
        onChange={() => {}}
      />,
    );

    expect(html).toContain("Intro");
    expect(html).toContain("Hero");
  });

  it("keeps an unknown component instead of dropping it", () => {
    const html = renderToStaticMarkup(
      <BlockList
        blocks={[{ id: "b1", type: "missing", props: { text: "x" } }]}
        components={[hero]}
        onChange={() => {}}
      />,
    );

    expect(html).toContain("missing");
    expect(html).toContain("kept unchanged");
    expect(html).toContain("&quot;text&quot;");
  });

  it("locks the structure of a templated page", () => {
    const html = renderToStaticMarkup(
      <BlockList
        blocks={[{ id: "b1", type: "hero", props: { heading: "Hi" } }]}
        components={[hero]}
        isStructureLocked
        templateName="News article"
        onChange={() => {}}
      />,
    );

    expect(html).toContain("News article");
    expect(html).toContain("structure is fixed");
    expect(html).not.toContain("Add block");
    expect(html).not.toContain('aria-label="Move block up"');
    expect(html).not.toContain('aria-label="Remove block"');
  });
});
