import type { components } from "@/shared/api/types.gen";

/** One block type as the API describes it. */
export type Component = components["schemas"]["Component"];

/** The block types a page can contain. */
export type ComponentList = components["schemas"]["ComponentList"];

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
