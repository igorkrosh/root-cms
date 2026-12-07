import type { components } from "@/shared/api/types.gen";

/** One block type as the API describes it. */
export type Component = components["schemas"]["Component"];

/** The block types a page can contain. */
export type ComponentList = components["schemas"]["ComponentList"];

/** One reusable page template and its current version. */
export type PageTemplate = components["schemas"]["PageTemplate"];

/** A page template as the list returns it. */
export type PageTemplateSummary = components["schemas"]["PageTemplateSummary"];

/** One page of page templates. */
export type PageTemplateList = components["schemas"]["PageTemplateList"];

/** One slot in a page template. */
export type PageTemplateBlock = components["schemas"]["PageTemplateBlock"];

/** One page bound to a page template. */
export type PageTemplateUsage = components["schemas"]["PageTemplateUsage"];

/** One page of page template usages. */
export type PageTemplateUsageList = components["schemas"]["PageTemplateUsageList"];

/** Progress of a background page template roll-out. */
export type PageTemplateRollout = components["schemas"]["PageTemplateRollout"];

/** One immutable version of a page template, as the list returns it. */
export type PageTemplateVersionSummary =
  components["schemas"]["PageTemplateVersionSummary"];

/** One page of template versions. */
export type PageTemplateVersionList =
  components["schemas"]["PageTemplateVersionList"];

/** One immutable template version with its slots. */
export type PageTemplateVersion = components["schemas"]["PageTemplateVersion"];

/** Body of `PUT /api/v1/sites/{siteID}/templates/{templateID}/current-version`. */
export type SetPageTemplateCurrentVersionRequest =
  components["schemas"]["SetPageTemplateCurrentVersionRequest"];

/** Body of `POST /api/v1/sites/{siteID}/templates`. */
export type CreatePageTemplateRequest =
  components["schemas"]["CreatePageTemplateRequest"];

/** Body of `PUT /api/v1/sites/{siteID}/templates/{templateID}`. */
export type UpdatePageTemplateRequest =
  components["schemas"]["UpdatePageTemplateRequest"];

/** Body of `POST /api/v1/sites/{siteID}/templates/{templateID}/rollouts`. */
export type CreatePageTemplateRolloutRequest =
  components["schemas"]["CreatePageTemplateRolloutRequest"];

/** The subset of JSON Schema the props form understands. */
export type JSONSchema = {
  $ref?: string;
  $defs?: Record<string, JSONSchema>;
  type?: string;
  title?: string;
  description?: string;
  format?: string;
  enum?: unknown[];
  default?: unknown;
  required?: string[];
  properties?: Record<string, JSONSchema>;
  items?: JSONSchema;
  minimum?: number;
  maximum?: number;
};

/** The API types `props` as a free-form object. */
export type PropsValue = Record<string, unknown>;

/** One block of the editor; the page feature stores it as is. */
export type ContentBlock = {
  id: string;
  slot_id?: string;
  type: string;
  label?: string;
  props: PropsValue;
};

/** Follows a local `$ref` (`#/$defs/Name`) to its definition. */
export function resolveSchema(root: JSONSchema, schema: JSONSchema): JSONSchema {
  if (!schema.$ref || !root.$defs) {
    return schema;
  }

  const match = /^#\/\$defs\/(.+)$/.exec(schema.$ref);
  const resolved = match ? root.$defs[match[1]] : undefined;

  return resolved ?? schema;
}

/** The label of a field: its schema title or a humanized property name. */
export function fieldLabel(name: string, schema: JSONSchema): string {
  if (schema.title) {
    return schema.title;
  }

  const words = name.replace(/[_-]/g, " ");
  return words.charAt(0).toUpperCase() + words.slice(1);
}

/** A deep copy of a component example, so edits never touch the query cache. */
export function cloneProps(value: PropsValue): PropsValue {
  return JSON.parse(JSON.stringify(value)) as PropsValue;
}

/** One change between two template versions, compared by slot id. */
export type TemplateDiff = {
  layout: { from: string; to: string } | null;
  added: PageTemplateBlock[];
  removed: PageTemplateBlock[];
  typeChanged: { slot: PageTemplateBlock; from: string; to: string }[];
  labelChanged: { slot: PageTemplateBlock; from: string; to: string }[];
  moved: { slot: PageTemplateBlock; from: number; to: number }[];
};

/** Compares the current structure with a selected version. */
export function diffTemplates(
  current: { layout: string; blocks: PageTemplateBlock[] },
  selected: PageTemplateVersion,
): TemplateDiff {
  const from = new Map(
    current.blocks.map((slot, index) => [slot.slot_id, { slot, index }]),
  );
  const to = new Map(
    selected.blocks.map((slot, index) => [slot.slot_id, { slot, index }]),
  );

  const added = selected.blocks.filter((slot) => !from.has(slot.slot_id));
  const removed = current.blocks.filter((slot) => !to.has(slot.slot_id));
  const typeChanged: TemplateDiff["typeChanged"] = [];
  const labelChanged: TemplateDiff["labelChanged"] = [];
  const moved: TemplateDiff["moved"] = [];

  for (const slot of selected.blocks) {
    const previous = from.get(slot.slot_id);
    const next = to.get(slot.slot_id);
    if (!previous || !next) {
      continue;
    }
    if (previous.slot.type !== slot.type) {
      typeChanged.push({ slot, from: previous.slot.type, to: slot.type });
    }
    const previousLabel = previous.slot.label?.trim() ?? "";
    const nextLabel = slot.label?.trim() ?? "";
    if (previousLabel !== nextLabel) {
      labelChanged.push({ slot, from: previousLabel, to: nextLabel });
    }
    if (previous.index !== next.index) {
      moved.push({ slot, from: previous.index, to: next.index });
    }
  }

  return {
    layout:
      current.layout === selected.layout
        ? null
        : { from: current.layout, to: selected.layout },
    added,
    removed,
    typeChanged,
    labelChanged,
    moved,
  };
}
