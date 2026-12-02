"use client";

import { Button, Card, Label, ListBox, Select } from "@heroui/react";
import { ArrowDown, ArrowUp, Copy, Plus, Trash2, TriangleAlert } from "lucide-react";
import { useState } from "react";

import { cloneProps, type Component, type ContentBlock } from "../model";
import { PropsForm } from "./PropsForm";

/** The ordered blocks of a page: add, edit, reorder, duplicate, remove. */
export function BlockList({
  blocks,
  components,
  onChange,
  isDisabled = false,
  formKey = 0,
}: {
  blocks: ContentBlock[];
  components: Component[];
  onChange: (next: ContentBlock[]) => void;
  isDisabled?: boolean;
  formKey?: number;
}) {
  const byType = new Map(components.map((component) => [component.type, component]));
  const [selectedType, setSelectedType] = useState(components[0]?.type ?? "");

  function update(index: number, next: ContentBlock) {
    onChange(blocks.map((block, position) => (position === index ? next : block)));
  }

  function move(index: number, delta: number) {
    const target = index + delta;
    if (target < 0 || target >= blocks.length) {
      return;
    }

    const next = [...blocks];
    [next[index], next[target]] = [next[target], next[index]];
    onChange(next);
  }

  function duplicate(index: number) {
    const block = blocks[index];
    const next = [...blocks];
    next.splice(index + 1, 0, {
      id: crypto.randomUUID(),
      type: block.type,
      props: cloneProps(block.props),
    });
    onChange(next);
  }

  function remove(index: number) {
    onChange(blocks.filter((_, position) => position !== index));
  }

  function add() {
    const component = byType.get(selectedType);
    if (!component) {
      return;
    }

    onChange([
      ...blocks,
      {
        id: crypto.randomUUID(),
        type: component.type,
        props: cloneProps(component.example),
      },
    ]);
  }

  return (
    <div className="flex flex-col gap-3">
      {blocks.map((block, index) => {
        const component = byType.get(block.type);

        return (
          <Card key={block.id}>
            <Card.Header className="flex flex-row items-center justify-between gap-3">
              <div className="min-w-0">
                <Card.Title className="truncate">
                  {component?.title ?? block.type}
                </Card.Title>
                <Card.Description>{block.type}</Card.Description>
              </div>

              {!isDisabled ? (
                <div className="flex shrink-0 items-center gap-1">
                  <Button
                    isIconOnly
                    aria-label="Move block up"
                    isDisabled={index === 0}
                    size="sm"
                    variant="ghost"
                    onPress={() => move(index, -1)}
                  >
                    <ArrowUp aria-hidden className="size-4" />
                  </Button>
                  <Button
                    isIconOnly
                    aria-label="Move block down"
                    isDisabled={index === blocks.length - 1}
                    size="sm"
                    variant="ghost"
                    onPress={() => move(index, 1)}
                  >
                    <ArrowDown aria-hidden className="size-4" />
                  </Button>
                  <Button
                    isIconOnly
                    aria-label="Duplicate block"
                    size="sm"
                    variant="ghost"
                    onPress={() => duplicate(index)}
                  >
                    <Copy aria-hidden className="size-4" />
                  </Button>
                  <Button
                    isIconOnly
                    aria-label="Remove block"
                    className="text-danger"
                    size="sm"
                    variant="ghost"
                    onPress={() => remove(index)}
                  >
                    <Trash2 aria-hidden className="size-4" />
                  </Button>
                </div>
              ) : null}
            </Card.Header>

            <Card.Content>
              {component ? (
                <PropsForm
                  key={`${block.id}-${formKey}`}
                  isDisabled={isDisabled}
                  schema={component.schema}
                  value={block.props}
                  onChange={(props) => update(index, { ...block, props })}
                />
              ) : (
                <div className="flex flex-col gap-2">
                  <p className="flex items-center gap-2 text-sm text-danger">
                    <TriangleAlert aria-hidden className="size-4" />
                    Unknown component “{block.type}”. It is kept unchanged.
                  </p>
                  <pre className="overflow-auto rounded-lg bg-surface-secondary p-3 text-xs text-muted">
                    {JSON.stringify(block.props, null, 2)}
                  </pre>
                </div>
              )}
            </Card.Content>
          </Card>
        );
      })}

      {isDisabled || components.length === 0 ? null : (
        <div className="flex flex-col gap-2 sm:flex-row sm:items-end">
          <Select
            className="sm:max-w-xs"
            selectedKey={selectedType || null}
            variant="secondary"
            onSelectionChange={(key) => setSelectedType(key === null ? "" : String(key))}
          >
            <Label>Component</Label>
            <Select.Trigger>
              <Select.Value />
              <Select.Indicator />
            </Select.Trigger>
            <Select.Popover>
              <ListBox>
                {components.map((component) => (
                  <ListBox.Item
                    key={component.type}
                    id={component.type}
                    textValue={component.title}
                  >
                    {component.title}
                    <ListBox.ItemIndicator />
                  </ListBox.Item>
                ))}
              </ListBox>
            </Select.Popover>
          </Select>
          <Button isDisabled={!selectedType} onPress={add}>
            <Plus aria-hidden className="size-4" />
            Add block
          </Button>
        </div>
      )}

      {blocks.length === 0 ? (
        <p className="text-sm text-muted">
          No blocks yet. Add the first one to start building the page.
        </p>
      ) : null}
    </div>
  );
}
