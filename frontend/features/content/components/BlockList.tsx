"use client";

import {
  Button,
  Card,
  Dropdown,
  Input,
  Label,
  TextField,
  Tooltip,
} from "@heroui/react";
import {
  ArrowDown,
  ArrowUp,
  Blocks,
  ChevronDown,
  Copy,
  Lock,
  Plus,
  Trash2,
  TriangleAlert,
} from "lucide-react";
import { useState, type ReactNode } from "react";

import { cloneProps, type Component, type ContentBlock } from "../model";
import { PropsForm } from "./PropsForm";

/** The ordered blocks of a page: add, edit, reorder, duplicate, remove. */
export function BlockList({
  blocks,
  components,
  onChange,
  isDisabled = false,
  isStructureLocked = false,
  templateName,
  formKey = 0,
}: {
  blocks: ContentBlock[];
  components: Component[];
  onChange: (next: ContentBlock[]) => void;
  isDisabled?: boolean;
  isStructureLocked?: boolean;
  templateName?: string;
  formKey?: number;
}) {
  const byType = new Map(components.map((component) => [component.type, component]));
  const [collapsed, setCollapsed] = useState<Record<string, boolean>>({});
  const canChangeStructure = !isDisabled && !isStructureLocked;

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

  function add(type: string) {
    const component = byType.get(type);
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

  function focusBlock(id: string) {
    setCollapsed((current) => ({ ...current, [id]: false }));
    requestAnimationFrame(() => {
      document
        .getElementById(`block-${id}`)
        ?.scrollIntoView({ behavior: "smooth", block: "start" });
    });
  }

  return (
    <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_300px]">
      <div className="flex min-w-0 flex-col gap-3">
        <div className="space-y-1">
          <h2 className="flex items-center gap-2 text-lg font-semibold tracking-tight">
            <Blocks aria-hidden className="size-4" />
            Blocks
          </h2>
          {isStructureLocked ? (
            <p className="flex items-start gap-2 text-sm text-muted">
              <Lock aria-hidden className="mt-0.5 size-4 shrink-0" />
              <span>
                The structure is fixed by the page template
                {templateName ? (
                  <>
                    {" "}
                    <span className="text-foreground">{templateName}</span>
                  </>
                ) : null}
                . Fill the content; blocks cannot be added, removed or reordered.
              </span>
            </p>
          ) : (
            <p className="text-sm text-muted">
              This version is an ordered list of blocks. Forms are generated from
              each component&apos;s schema.
            </p>
          )}
        </div>

        {blocks.map((block, index) => {
          const component = byType.get(block.type);
          const isKnown = component !== undefined;
          const isCollapsed = collapsed[block.id] ?? false;
          const label = block.label?.trim() ?? "";
          const title = label || component?.title || block.type;
          const subtitle = label ? component?.title : undefined;

          return (
            <Card
              key={block.id}
              className="scroll-mt-24 overflow-hidden"
              id={`block-${block.id}`}
            >
              <Card.Header className="flex flex-row flex-wrap items-center gap-3 py-3">
                <span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-default text-xs font-semibold tabular-nums text-muted">
                  {index + 1}
                </span>
                <div className="min-w-0 flex-1">
                  <Card.Title className="flex min-w-0 items-center gap-1.5 text-base">
                    <span className="truncate">{title}</span>
                    {isKnown ? null : (
                      <TriangleAlert aria-hidden className="size-3.5 shrink-0 text-danger" />
                    )}
                  </Card.Title>
                  {subtitle ? <Card.Description>{subtitle}</Card.Description> : null}
                </div>

                <div className="ms-auto flex shrink-0 items-center gap-1">
                  <BlockAction
                    label={isCollapsed ? "Expand block" : "Collapse block"}
                    onPress={() =>
                      setCollapsed((current) => ({
                        ...current,
                        [block.id]: !current[block.id],
                      }))
                    }
                  >
                    <ChevronDown
                      aria-hidden
                      className={`size-4 transition-transform ${
                        isCollapsed ? "-rotate-90" : ""
                      }`}
                    />
                  </BlockAction>
                </div>
              </Card.Header>

              {isCollapsed ? null : (
                <Card.Content className="flex flex-col gap-4 border-t border-border pt-4">
                  <TextField
                    isDisabled={isDisabled}
                    value={block.label ?? ""}
                    variant="secondary"
                    onChange={(next) => update(index, { ...block, label: next })}
                  >
                    <Label>Block label</Label>
                    <Input
                      maxLength={100}
                      placeholder={component?.title ?? block.type}
                    />
                  </TextField>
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
              )}
            </Card>
          );
        })}

        {canChangeStructure ? (
          <div className="flex flex-col gap-2">
            {components.length === 0 ? null : (
              <Dropdown className="w-full">
                <Button
                  className="h-12 w-full justify-center border border-dashed border-border bg-transparent text-muted"
                  variant="ghost"
                >
                  <Plus aria-hidden className="size-4" />
                  {blocks.length === 0 ? "Add the first block" : "Add block"}
                </Button>
                <Dropdown.Popover>
                  <Dropdown.Menu onAction={(key) => add(String(key))}>
                    {components.map((component) => (
                      <Dropdown.Item
                        key={component.type}
                        id={component.type}
                        textValue={component.title}
                      >
                        <Label>{component.title}</Label>
                      </Dropdown.Item>
                    ))}
                  </Dropdown.Menu>
                </Dropdown.Popover>
              </Dropdown>
            )}
          </div>
        ) : null}
      </div>

      <aside className="flex min-w-0 flex-col gap-3">
        <div className="flex items-center justify-between gap-2">
          <h3 className="text-sm font-medium text-foreground">Block order</h3>
          <span className="text-xs tabular-nums text-muted">{blocks.length}</span>
        </div>

        {blocks.length > 0 ? (
          <ol className="flex flex-col gap-3">
            {blocks.map((block, index) => {
              const component = byType.get(block.type);
              const isKnown = component !== undefined;
              const label = block.label?.trim() ?? "";
              const title = label || component?.title || block.type;
              const subtitle = label ? component?.title : undefined;

              return (
                <li key={block.id}>
                  <Card>
                    <div className="flex items-center gap-2">
                      <span className="flex size-6 shrink-0 items-center justify-center rounded-full bg-default text-xs font-semibold tabular-nums text-muted">
                        {index + 1}
                      </span>
                      <button
                        className="min-w-0 flex-1 text-left"
                        type="button"
                        onClick={() => focusBlock(block.id)}
                      >
                        <span className="flex items-center gap-1.5 truncate text-sm font-medium text-foreground">
                          <span className="truncate">{title}</span>
                          {isKnown ? null : (
                            <TriangleAlert
                              aria-hidden
                              className="size-3.5 shrink-0 text-danger"
                            />
                          )}
                        </span>
                        {subtitle ? (
                          <span className="block truncate text-xs text-muted">
                            {subtitle}
                          </span>
                        ) : null}
                      </button>
                    </div>

                    {canChangeStructure ? (
                      <div className="flex items-center justify-end gap-0.5">
                        <BlockAction
                          isDisabled={index === 0}
                          label="Move block up"
                          onPress={() => move(index, -1)}
                        >
                          <ArrowUp aria-hidden className="size-4" />
                        </BlockAction>
                        <BlockAction
                          isDisabled={index === blocks.length - 1}
                          label="Move block down"
                          onPress={() => move(index, 1)}
                        >
                          <ArrowDown aria-hidden className="size-4" />
                        </BlockAction>
                        <BlockAction
                          label="Duplicate block"
                          onPress={() => duplicate(index)}
                        >
                          <Copy aria-hidden className="size-4" />
                        </BlockAction>
                        <BlockAction
                          danger
                          label="Remove block"
                          onPress={() => remove(index)}
                        >
                          <Trash2 aria-hidden className="size-4" />
                        </BlockAction>
                      </div>
                    ) : null}
                  </Card>
                </li>
              );
            })}
          </ol>
        ) : (
          <p className="text-sm text-muted">No blocks yet.</p>
        )}
      </aside>
    </div>
  );
}

function BlockAction({
  label,
  danger = false,
  isDisabled = false,
  onPress,
  children,
}: {
  label: string;
  danger?: boolean;
  isDisabled?: boolean;
  onPress: () => void;
  children: ReactNode;
}) {
  return (
    <Tooltip delay={0}>
      <Button
        isIconOnly
        aria-label={label}
        className={danger ? "text-danger" : undefined}
        isDisabled={isDisabled}
        size="sm"
        variant="ghost"
        onPress={onPress}
      >
        {children}
      </Button>
      <Tooltip.Content>{label}</Tooltip.Content>
    </Tooltip>
  );
}
