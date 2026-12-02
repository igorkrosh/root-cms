"use client";

import {
  Description,
  Input,
  Label,
  ListBox,
  Select,
  Switch,
  TextArea,
  TextField,
} from "@heroui/react";
import { useState } from "react";

import { FormError } from "@/shared/ui/FormError";

import { fieldLabel, resolveSchema, type JSONSchema, type PropsValue } from "../model";

/** A form built from a component's JSON Schema. */
export function PropsForm({
  schema,
  value,
  onChange,
  isDisabled = false,
}: {
  schema: JSONSchema;
  value: PropsValue;
  onChange: (next: PropsValue) => void;
  isDisabled?: boolean;
}) {
  const resolved = resolveSchema(schema, schema);
  const properties = resolved.properties ?? {};
  const required = new Set(resolved.required ?? []);

  return (
    <div className="flex flex-col gap-3">
      {Object.entries(properties).map(([name, node]) => (
        <Field
          key={name}
          isDisabled={isDisabled}
          isRequired={required.has(name)}
          name={name}
          root={schema}
          schema={resolveSchema(schema, node)}
          value={value[name]}
          onChange={(next) => onChange({ ...value, [name]: next })}
        />
      ))}
    </div>
  );
}

function Field({
  name,
  schema,
  root,
  value,
  onChange,
  isRequired,
  isDisabled,
}: {
  name: string;
  schema: JSONSchema;
  root: JSONSchema;
  value: unknown;
  onChange: (next: unknown) => void;
  isRequired: boolean;
  isDisabled: boolean;
}) {
  const label = fieldLabel(name, schema);
  const description = schema.description ? <Description>{schema.description}</Description> : null;

  if (schema.enum && schema.type === "string") {
    const selected = typeof value === "string" && value !== "" ? value : null;

    return (
      <Select
        isDisabled={isDisabled}
        isRequired={isRequired}
        placeholder={label}
        selectedKey={selected}
        variant="secondary"
        onSelectionChange={(key) => onChange(key === null ? "" : String(key))}
      >
        <Label>{label}</Label>
        <Select.Trigger>
          <Select.Value />
          <Select.Indicator />
        </Select.Trigger>
        <Select.Popover>
          <ListBox>
            {schema.enum.map((option) => {
              const optionValue = String(option);

              return (
                <ListBox.Item key={optionValue} id={optionValue} textValue={optionValue}>
                  {optionValue}
                  <ListBox.ItemIndicator />
                </ListBox.Item>
              );
            })}
          </ListBox>
        </Select.Popover>
        {description}
      </Select>
    );
  }

  switch (schema.type) {
    case "string":
      if (schema.format === "textarea") {
        return (
          <TextField
            isDisabled={isDisabled}
            isRequired={isRequired}
            value={typeof value === "string" ? value : ""}
            variant="secondary"
            onChange={(next) => onChange(next)}
          >
            <Label>{label}</Label>
            <TextArea className="font-mono text-sm" rows={8} />
            {description}
          </TextField>
        );
      }

      return (
        <TextField
          isDisabled={isDisabled}
          isRequired={isRequired}
          value={typeof value === "string" ? value : ""}
          variant="secondary"
          onChange={(next) => onChange(next)}
        >
          <Label>{label}</Label>
          <Input />
          {description}
        </TextField>
      );

    case "integer":
    case "number": {
      const text = typeof value === "number" ? String(value) : "";

      return (
        <TextField
          isDisabled={isDisabled}
          isRequired={isRequired}
          value={text}
          variant="secondary"
          onChange={(next) => {
            if (next.trim() === "") {
              onChange(undefined);
              return;
            }
            const parsed = Number(next);
            onChange(Number.isNaN(parsed) ? next : parsed);
          }}
        >
          <Label>{label}</Label>
          <Input inputMode={schema.type === "integer" ? "numeric" : "decimal"} />
          {description}
        </TextField>
      );
    }

    case "boolean":
      return (
        <Switch
          isDisabled={isDisabled}
          isSelected={Boolean(value)}
          onChange={(next) => onChange(next)}
        >
          <Switch.Control>
            <Switch.Thumb />
          </Switch.Control>
          <Switch.Content>
            <Label>{label}</Label>
            {description}
          </Switch.Content>
        </Switch>
      );

    default:
      return (
        <JSONField
          isDisabled={isDisabled}
          label={label}
          root={root}
          schema={schema}
          value={value}
          onChange={onChange}
        />
      );
  }
}

/** Fallback for schemas the form does not understand: edit the JSON directly. */
function JSONField({
  label,
  value,
  onChange,
  schema,
  root,
  isDisabled,
}: {
  label: string;
  value: unknown;
  onChange: (next: unknown) => void;
  schema: JSONSchema;
  root: JSONSchema;
  isDisabled: boolean;
}) {
  const initial = JSON.stringify(value ?? defaultValue(schema, root), null, 2);
  const [text, setText] = useState(initial);
  const [error, setError] = useState<string | null>(null);

  function handleChange(next: string) {
    setText(next);
    try {
      onChange(JSON.parse(next));
      setError(null);
    } catch {
      setError("This value must be valid JSON.");
    }
  }

  return (
    <TextField
      isDisabled={isDisabled}
      value={text}
      variant="secondary"
      onChange={handleChange}
    >
      <Label>{label} (JSON)</Label>
      <TextArea className="font-mono text-sm" rows={6} />
      <FormError>{error}</FormError>
    </TextField>
  );
}

function defaultValue(schema: JSONSchema, root: JSONSchema): unknown {
  if (schema.default !== undefined) {
    return schema.default;
  }
  switch (schema.type) {
    case "string":
      return "";
    case "number":
    case "integer":
      return 0;
    case "boolean":
      return false;
    case "array":
      return [];
    case "object": {
      const resolved = resolveSchema(root, schema);
      const result: Record<string, unknown> = {};
      for (const [name, node] of Object.entries(resolved.properties ?? {})) {
        result[name] = defaultValue(resolveSchema(root, node), root);
      }
      return result;
    }
    default:
      return null;
  }
}
