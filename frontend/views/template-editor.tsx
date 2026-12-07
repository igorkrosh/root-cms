"use client";

import {
  Button,
  Card,
  Description,
  Input,
  Label,
  ListBox,
  Modal,
  Pagination,
  Select,
  Table,
  Tabs,
  TextField,
  Tooltip,
  useOverlayState,
} from "@heroui/react";
import {
  ArrowDown,
  ArrowLeft,
  ArrowUp,
  Check,
  GitCompare,
  Plus,
  RotateCcw,
  Save,
  Trash2,
  Upload,
} from "lucide-react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useCallback, useEffect, useRef, useState, type ReactNode } from "react";

import { useSession } from "@/features/auth";
import {
  TEMPLATE_VERSIONS_PAGE_SIZE,
  useComponents,
  useCreatePageTemplateRollout,
  useDeletePageTemplate,
  usePageTemplate,
  usePageTemplateRollout,
  usePageTemplateUsages,
  usePageTemplateVersion,
  usePageTemplateVersions,
  diffTemplates,
  useSetPageTemplateCurrentVersion,
  useUpdatePageTemplate,
  type PageTemplate,
  type PageTemplateBlock,
  type PageTemplateVersionSummary,
  type TemplateDiff,
} from "@/features/content";
import { PERMISSION_CONTENT_WRITE } from "@/features/page";
import { ApiError } from "@/shared/api/client";
import { FormError } from "@/shared/ui/FormError";

type TemplateDraft = {
  name: string;
  versionName: string;
  layout: string;
  blocks: PageTemplateBlock[];
};

type RolloutTarget = {
  id: string;
  name: string;
};

export default function TemplateEditor({
  siteID,
  templateID,
}: {
  siteID: string;
  templateID: string;
}) {
  const { data, error, isPending } = usePageTemplate(siteID, templateID);

  if (isPending) {
    return (
      <p className="text-sm text-muted" role="status">
        Loading…
      </p>
    );
  }

  if (error || !data) {
    return (
      <Card className="mx-auto w-full max-w-3xl">
        <Card.Header>
          <Card.Title>Template unavailable</Card.Title>
          <Card.Description>
            It does not exist or you are not a member of the site.
          </Card.Description>
        </Card.Header>
      </Card>
    );
  }

  return <TemplateContent siteID={siteID} template={data} templateID={templateID} />;
}

function TemplateContent({
  siteID,
  templateID,
  template,
}: {
  siteID: string;
  templateID: string;
  template: PageTemplate;
}) {
  const router = useRouter();
  const searchParams = useSearchParams();
  const requestedTab = searchParams.get("tab") === "versions" ? "versions" : "structure";
  const { data: session } = useSession();
  const { data: componentsData } = useComponents();
  const usagesQuery = usePageTemplateUsages(siteID, templateID);

  const [versionPage, setVersionPage] = useState(1);
  const versionsQuery = usePageTemplateVersions(
    siteID,
    templateID,
    versionPage,
    TEMPLATE_VERSIONS_PAGE_SIZE,
  );

  const update = useUpdatePageTemplate(siteID, templateID);
  const setCurrent = useSetPageTemplateCurrentVersion(siteID, templateID);
  const remove = useDeletePageTemplate(siteID);
  const createRollout = useCreatePageTemplateRollout(siteID, templateID);

  const canWrite = session?.permissions.includes(PERMISSION_CONTENT_WRITE) ?? false;

  const [draft, setDraft] = useState<TemplateDraft | null>(null);
  const [saved, setSaved] = useState<TemplateDraft | null>(null);
  const [removed, setRemoved] = useState<PageTemplateBlock[]>([]);
  const [currentVersionID, setCurrentVersionID] = useState(template.current_version_id);
  const [actionError, setActionError] = useState<string | null>(null);
  const [deleteError, setDeleteError] = useState<string | null>(null);
  const [currentError, setCurrentError] = useState<string | null>(null);
  const [rolloutError, setRolloutError] = useState<string | null>(null);
  const [rolloutID, setRolloutID] = useState<string | null>(null);
  const [pendingCurrent, setPendingCurrent] =
    useState<PageTemplateVersionSummary | null>(null);
  const [pendingRollout, setPendingRollout] = useState<RolloutTarget | null>(null);
  const [compareID, setCompareID] = useState<string | null>(null);

  const loadedVersion = useRef<string | null>(null);
  const deleteState = useOverlayState();
  const currentState = useOverlayState();
  const rolloutState = useOverlayState();
  const compareState = useOverlayState();

  const compareQuery = usePageTemplateVersion(siteID, templateID, compareID);
  const rollout = usePageTemplateRollout(siteID, templateID, rolloutID);

  const applyTemplate = useCallback((next: PageTemplate) => {
    loadedVersion.current = next.current_version_id;
    const value: TemplateDraft = {
      name: next.name,
      versionName: next.version_name,
      layout: next.layout,
      blocks: cloneSlots(next.blocks),
    };
    setDraft(value);
    setSaved(value);
    setRemoved(cloneSlots(next.removed_blocks));
    setCurrentVersionID(next.current_version_id);
  }, []);

  useEffect(() => {
    if (loadedVersion.current === template.current_version_id) {
      return;
    }
    applyTemplate(template);
    setVersionPage(1);
  }, [template, applyTemplate]);

  const refetchUsages = usagesQuery.refetch;
  const rolloutCompleted = rollout.data?.status === "completed";
  const rolloutActive =
    rolloutID !== null &&
    (rollout.data === undefined ||
      rollout.data.status === "queued" ||
      rollout.data.status === "running");

  useEffect(() => {
    if (rolloutCompleted) {
      void refetchUsages();
    }
  }, [rolloutCompleted, refetchUsages]);

  if (!draft || !saved) {
    return (
      <p className="text-sm text-muted" role="status">
        Loading…
      </p>
    );
  }

  const components = componentsData?.items ?? [];
  const layoutOptions = layoutsFor(draft.layout, componentsData?.layouts ?? []);
  const dirty = !sameTemplate(draft, saved);
  const usages = usagesQuery.data?.items ?? [];
  const usagesTotal = usagesQuery.data?.total ?? 0;

  const versions = versionsQuery.data?.items ?? [];
  const versionsTotal = versionsQuery.data?.total ?? 0;
  const versionPages = Math.max(
    1,
    Math.ceil(versionsTotal / TEMPLATE_VERSIONS_PAGE_SIZE),
  );
  const firstVersion = versionsTotal === 0 ? 0 : (versionPage - 1) * TEMPLATE_VERSIONS_PAGE_SIZE + 1;
  const lastVersion = Math.min(versionPage * TEMPLATE_VERSIONS_PAGE_SIZE, versionsTotal);

  function handleSave() {
    if (!draft) {
      return;
    }
    setActionError(null);

    update.mutate(
      {
        name: draft.name,
        version_name: draft.versionName,
        layout: draft.layout,
        blocks: draft.blocks,
      },
      {
        onSuccess: (updated) => {
          applyTemplate(updated);
          setVersionPage(1);
        },
        onError: (cause) => setActionError(templateErrorMessage(cause)),
      },
    );
  }

  function openSetCurrent(version: PageTemplateVersionSummary) {
    setCurrentError(null);
    setPendingCurrent(version);
    currentState.open();
  }

  function confirmSetCurrent() {
    if (!pendingCurrent) {
      return;
    }
    if (
      dirty &&
      !window.confirm(
        "You have unsaved changes. Discard them and switch to the selected template version?",
      )
    ) {
      return;
    }
    setCurrentError(null);

    setCurrent.mutate(pendingCurrent.id, {
      onSuccess: (updated) => {
        applyTemplate(updated);
        currentState.close();
        setPendingCurrent(null);
      },
      onError: (cause) => setCurrentError(templateErrorMessage(cause)),
    });
  }

  function openRollout(version: RolloutTarget) {
    setRolloutError(null);
    setPendingRollout(version);
    rolloutState.open();
  }

  function confirmRollout() {
    if (!pendingRollout) {
      return;
    }
    setRolloutError(null);

    createRollout.mutate(pendingRollout.id, {
      onSuccess: (created) => {
        setRolloutID(created.id);
        rolloutState.close();
        setPendingRollout(null);
      },
      onError: (cause) => setRolloutError(templateErrorMessage(cause)),
    });
  }

  function openCompare(version: PageTemplateVersionSummary) {
    setCompareID(version.id);
    compareState.open();
  }

  function confirmDelete() {
    setDeleteError(null);
    remove.mutate(templateID, {
      onSuccess: () => router.push(`/sites/${siteID}/templates`),
      onError: (cause) => setDeleteError(templateErrorMessage(cause)),
    });
  }

  function addSlot(type: string) {
    if (!draft) {
      return;
    }
    const component = components.find((item) => item.type === type);
    if (!component) {
      return;
    }
    setDraft({
      ...draft,
      blocks: [
        ...draft.blocks,
        { slot_id: crypto.randomUUID(), type: component.type, label: "" },
      ],
    });
  }

  function restoreSlot(slot: PageTemplateBlock) {
    if (!draft) {
      return;
    }
    setDraft({
      ...draft,
      blocks: [...draft.blocks, { ...slot }],
    });
    setRemoved((current) => current.filter((item) => item.slot_id !== slot.slot_id));
  }

  function updateSlot(index: number, next: PageTemplateBlock) {
    if (!draft) {
      return;
    }
    setDraft({
      ...draft,
      blocks: draft.blocks.map((slot, position) =>
        position === index ? next : slot,
      ),
    });
  }

  function moveSlot(index: number, delta: number) {
    if (!draft) {
      return;
    }
    const target = index + delta;
    if (target < 0 || target >= draft.blocks.length) {
      return;
    }
    const next = [...draft.blocks];
    [next[index], next[target]] = [next[target], next[index]];
    setDraft({ ...draft, blocks: next });
  }

  function removeSlot(index: number) {
    if (!draft) {
      return;
    }
    setDraft({
      ...draft,
      blocks: draft.blocks.filter((_, position) => position !== index),
    });
  }

  const compareVersion = compareQuery.data;
  const diff = compareVersion ? diffTemplates(saved, compareVersion) : null;

  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="min-w-0 space-y-1">
          <Link
            className="inline-flex items-center gap-1.5 text-sm text-muted hover:text-foreground"
            href={`/sites/${siteID}/templates`}
          >
            <ArrowLeft aria-hidden className="size-4" />
            Templates
          </Link>
          <h1 className="truncate text-2xl font-semibold tracking-tight">
            {saved.name || template.name}
          </h1>
          <p className="text-sm text-muted">
            Current version{" "}
            <span className="text-foreground">
              {versionLabel(saved.versionName, currentVersionID)}
            </span>{" "}
            <span className="font-mono text-xs text-muted">
              {currentVersionID.slice(0, 8)}…
            </span>{" "}
            · used by {usagesTotal} page{usagesTotal === 1 ? "" : "s"}
          </p>
        </div>
        {canWrite ? (
          <div className="flex flex-wrap items-center gap-2">
            <Button
              isDisabled={!dirty || update.isPending || draft.name.trim() === ""}
              onPress={handleSave}
            >
              <Save aria-hidden className="size-4" />
              {update.isPending ? "Saving…" : "Save new version"}
            </Button>
          </div>
        ) : null}
      </div>

      <FormError>{actionError}</FormError>

      <Tabs key={requestedTab} defaultSelectedKey={requestedTab}>
        <Tabs.ListContainer className="self-start">
          <Tabs.List aria-label="Template editor">
            <Tabs.Tab id="structure">
              Structure
              <Tabs.Indicator />
            </Tabs.Tab>
            <Tabs.Tab id="versions">
              Versions
              <Tabs.Indicator />
            </Tabs.Tab>
          </Tabs.List>
        </Tabs.ListContainer>

        <Tabs.Panel className="flex flex-col gap-6 pt-4" id="structure">
          <Card>
            <Card.Header>
              <Card.Title>Template</Card.Title>
              <Card.Description>
                Saving appends an immutable version. Pages keep their pinned
                version until a roll-out.
              </Card.Description>
            </Card.Header>
            <Card.Content className="grid gap-4 sm:grid-cols-2">
              <TextField
                isDisabled={!canWrite}
                isRequired
                value={draft.name}
                variant="secondary"
                onChange={(name) => setDraft({ ...draft, name })}
              >
                <Label>Name</Label>
                <Input maxLength={120} />
              </TextField>
              <TextField
                isDisabled={!canWrite}
                value={draft.versionName}
                variant="secondary"
                onChange={(versionName) => setDraft({ ...draft, versionName })}
              >
                <Label>Version name</Label>
                <Input maxLength={500} placeholder="Before the redesign" />
              </TextField>
              <Select
                isDisabled={!canWrite}
                placeholder="Layout"
                selectedKey={draft.layout}
                variant="secondary"
                onSelectionChange={(key) => {
                  if (key === null) {
                    return;
                  }
                  setDraft({ ...draft, layout: String(key) });
                }}
              >
                <Label>Layout</Label>
                <Select.Trigger>
                  <Select.Value />
                  <Select.Indicator />
                </Select.Trigger>
                <Select.Popover>
                  <ListBox>
                    {layoutOptions.map((layout) => (
                      <ListBox.Item
                        key={layout.name}
                        id={layout.name}
                        textValue={layout.title}
                      >
                        {layout.title}
                        <ListBox.ItemIndicator />
                      </ListBox.Item>
                    ))}
                  </ListBox>
                </Select.Popover>
                <Description>
                  Layouts are code in the theme. Only the name is stored here.
                </Description>
              </Select>
            </Card.Content>
          </Card>

          <Card>
            <Card.Header>
              <Card.Title>Slots</Card.Title>
              <Card.Description>
                The strict order of blocks. A page cannot add, remove or reorder
                them; it fills the content only.
              </Card.Description>
            </Card.Header>
            <Card.Content className="flex flex-col gap-3">
              {draft.blocks.map((slot, index) => {
                const component = components.find((item) => item.type === slot.type);
                return (
                  <div
                    key={slot.slot_id}
                    className="flex flex-wrap items-start gap-3 rounded-lg border border-border p-3"
                  >
                    <span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-default text-xs font-semibold tabular-nums text-muted">
                      {index + 1}
                    </span>
                    <div className="grid min-w-0 flex-1 gap-3 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
                      <Select
                        isDisabled={!canWrite}
                        placeholder="Component"
                        selectedKey={slot.type}
                        variant="secondary"
                        onSelectionChange={(key) => {
                          if (key === null) {
                            return;
                          }
                          const nextType = String(key);
                          const nextComponent = components.find(
                            (item) => item.type === nextType,
                          );
                          if (!nextComponent) {
                            return;
                          }
                          updateSlot(index, { ...slot, type: nextType });
                        }}
                      >
                        <Label>Component</Label>
                        <Select.Trigger>
                          <Select.Value />
                          <Select.Indicator />
                        </Select.Trigger>
                        <Select.Popover>
                          <ListBox>
                            {components.map((item) => (
                              <ListBox.Item
                                key={item.type}
                                id={item.type}
                                textValue={item.title}
                              >
                                {item.title}
                                <ListBox.ItemIndicator />
                              </ListBox.Item>
                            ))}
                          </ListBox>
                        </Select.Popover>
                      </Select>
                      <TextField
                        isDisabled={!canWrite}
                        value={slot.label ?? ""}
                        variant="secondary"
                        onChange={(label) => updateSlot(index, { ...slot, label })}
                      >
                        <Label>Slot label</Label>
                        <Input
                          maxLength={100}
                          placeholder={component?.title ?? slot.type}
                        />
                      </TextField>
                    </div>
                    {canWrite ? (
                      <div className="flex items-center gap-0.5">
                        <Button
                          isIconOnly
                          aria-label="Move slot up"
                          isDisabled={index === 0}
                          size="sm"
                          variant="ghost"
                          onPress={() => moveSlot(index, -1)}
                        >
                          <ArrowUp aria-hidden className="size-4" />
                        </Button>
                        <Button
                          isIconOnly
                          aria-label="Move slot down"
                          isDisabled={index === draft.blocks.length - 1}
                          size="sm"
                          variant="ghost"
                          onPress={() => moveSlot(index, 1)}
                        >
                          <ArrowDown aria-hidden className="size-4" />
                        </Button>
                        <Button
                          isIconOnly
                          aria-label="Remove slot"
                          className="text-danger"
                          size="sm"
                          variant="ghost"
                          onPress={() => removeSlot(index)}
                        >
                          <Trash2 aria-hidden className="size-4" />
                        </Button>
                      </div>
                    ) : null}
                  </div>
                );
              })}

              {draft.blocks.length === 0 ? (
                <p className="text-sm text-muted">
                  No slots yet. Add the first component below.
                </p>
              ) : null}

              {canWrite && components.length > 0 ? (
                <div className="flex flex-wrap gap-2">
                  {components.map((component) => (
                    <Button
                      key={component.type}
                      size="sm"
                      variant="secondary"
                      onPress={() => addSlot(component.type)}
                    >
                      <Plus aria-hidden className="size-4" />
                      {component.title}
                    </Button>
                  ))}
                </div>
              ) : null}

              <p className="text-xs text-muted">
                Removing a slot keeps the content of existing pages in an inactive
                pool. Restore the slot with the same id to bring it back on the
                next roll-out.
              </p>
            </Card.Content>
          </Card>

          {removed.length > 0 ? (
            <Card>
              <Card.Header>
                <Card.Title>Removed slots</Card.Title>
                <Card.Description>
                  Slots from earlier versions. Restoring one reuses its id, so the
                  page content comes back after the roll-out.
                </Card.Description>
              </Card.Header>
              <Card.Content className="flex flex-col gap-2">
                {removed.map((slot) => {
                  const component = components.find((item) => item.type === slot.type);
                  return (
                    <div
                      key={slot.slot_id}
                      className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-border px-3 py-2 text-sm"
                    >
                      <span className="min-w-0 truncate">
                        <span className="text-foreground">
                          {slot.label || component?.title || slot.type}
                        </span>
                        <span className="text-muted"> · {slot.type}</span>
                      </span>
                      {canWrite ? (
                        <Button
                          size="sm"
                          variant="secondary"
                          onPress={() => restoreSlot(slot)}
                        >
                          <RotateCcw aria-hidden className="size-4" />
                          Restore
                        </Button>
                      ) : null}
                    </div>
                  );
                })}
              </Card.Content>
            </Card>
          ) : null}

          {canWrite ? (
            <Card className="border border-danger/40 bg-danger/5">
              <Card.Header>
                <Card.Title className="text-danger">Danger zone</Card.Title>
                <Card.Description>
                  {usagesTotal > 0
                    ? "A template used by a page cannot be deleted. Delete those pages first."
                    : "Deleting the template removes every version. This cannot be undone."}
                </Card.Description>
              </Card.Header>
              <Card.Content>
                <Button
                  isDisabled={usagesTotal > 0}
                  variant="danger"
                  onPress={deleteState.open}
                >
                  <Trash2 aria-hidden className="size-4" />
                  Delete template
                </Button>
              </Card.Content>
            </Card>
          ) : null}
        </Tabs.Panel>

        <Tabs.Panel className="flex flex-col gap-6 pt-4" id="versions">
          <Card>
            <Card.Header>
              <Card.Title>Roll out the current version</Card.Title>
              <Card.Description>
                Current version{" "}
                <span className="text-foreground">
                  {versionLabel(saved.versionName, currentVersionID)}
                </span>{" "}
                is pinned on {usagesTotal} page{usagesTotal === 1 ? "" : "s"}.
                Rolling out repins every version of every bound page; it does not
                change which version new pages pin.
              </Card.Description>
            </Card.Header>
            <Card.Content className="flex flex-wrap items-center gap-2">
              <Button
                isDisabled={
                  dirty ||
                  usagesTotal === 0 ||
                  rolloutActive ||
                  createRollout.isPending
                }
                variant="secondary"
                onPress={() =>
                  openRollout({
                    id: currentVersionID,
                    name: saved.versionName,
                  })
                }
              >
                <Upload aria-hidden className="size-4" />
                Roll out current version
              </Button>
              {dirty ? (
                <span className="text-sm text-muted">
                  Save the template first.
                </span>
              ) : null}
              {!dirty && usagesTotal === 0 ? (
                <span className="text-sm text-muted">
                  No page is bound to this template yet.
                </span>
              ) : null}
            </Card.Content>
          </Card>

          <Card>
            <Card.Header>
              <Card.Title>Bound pages</Card.Title>
              <Card.Description>
                A version is rolled out to every version of every page below. Use
                “Roll out” on a version row; the current version is not rolled out
                automatically.
              </Card.Description>
            </Card.Header>
            <Card.Content className="flex flex-col gap-4">
              {usagesQuery.isPending ? (
                <p className="text-sm text-muted" role="status">
                  Loading usage…
                </p>
              ) : null}
              {usagesQuery.error ? (
                <FormError>Could not load the usage. Try again.</FormError>
              ) : null}

              {usages.length > 0 ? (
                <ul className="flex flex-col gap-2">
                  {usages.map((usage) => (
                    <li
                      key={usage.page_id}
                      className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-border px-3 py-2 text-sm"
                    >
                      <Link
                        className="min-w-0 truncate text-foreground hover:underline"
                        href={`/sites/${siteID}/pages/${usage.page_id}`}
                      >
                        {usage.path}
                      </Link>
                      <span className="text-xs text-muted">
                        {usage.page_status} · {usage.version_count} version
                        {usage.version_count === 1 ? "" : "s"}
                      </span>
                    </li>
                  ))}
                </ul>
              ) : null}
              {!usagesQuery.isPending && !usagesQuery.error && usages.length === 0 ? (
                <p className="text-sm text-muted">
                  No page uses this template yet.
                </p>
              ) : null}
            </Card.Content>
          </Card>

          <Card>
            <Card.Header>
              <Card.Title>Versions</Card.Title>
              <Card.Description>
                Immutable snapshots. “Set current” changes what new pages pin;
                existing pages change only on an explicit roll-out.
              </Card.Description>
            </Card.Header>
            <Card.Content className="flex flex-col gap-4">
              {versionsQuery.isPending ? (
                <p className="text-sm text-muted" role="status">
                  Loading versions…
                </p>
              ) : null}
              {versionsQuery.error ? (
                <FormError>Could not load the versions. Try again.</FormError>
              ) : null}

              {versions.length > 0 ? (
                <Table>
                  <Table.ScrollContainer>
                    <Table.Content
                      aria-label="Template versions"
                      className="min-w-[900px]"
                    >
                      <Table.Header>
                        <Table.Column className="w-[28%]" isRowHeader>
                          Version
                        </Table.Column>
                        <Table.Column className="w-[140px]">Layout</Table.Column>
                        <Table.Column className="w-[90px]">Slots</Table.Column>
                        <Table.Column className="w-[160px]">Pinned</Table.Column>
                        <Table.Column className="w-[190px]">Created</Table.Column>
                        <Table.Column className="w-[150px]">
                          <span className="sr-only">Actions</span>
                        </Table.Column>
                      </Table.Header>
                      <Table.Body>
                        {versions.map((version) => (
                          <Table.Row key={version.id}>
                            <Table.Cell>
                              <div className="flex min-w-0 flex-col">
                                <span className="flex min-w-0 items-center gap-2">
                                  <span className="truncate font-medium text-foreground">
                                    {versionLabel(version.name, version.id)}
                                  </span>
                                  {version.is_current ? (
                                    <span className="rounded-full bg-success-soft px-2 py-0.5 text-xs font-medium text-success-soft-foreground">
                                      Current
                                    </span>
                                  ) : null}
                                </span>
                                <span className="font-mono text-xs text-muted">
                                  {version.id.slice(0, 8)}…
                                </span>
                              </div>
                            </Table.Cell>
                            <Table.Cell>
                              <span className="font-mono text-xs text-muted">
                                {version.layout}
                              </span>
                            </Table.Cell>
                            <Table.Cell>
                              <span className="text-sm tabular-nums text-muted">
                                {version.slot_count}
                              </span>
                            </Table.Cell>
                            <Table.Cell>
                              <span className="text-sm text-muted">
                                {version.pinned_page_version_count} page version
                                {version.pinned_page_version_count === 1 ? "" : "s"}
                              </span>
                            </Table.Cell>
                            <Table.Cell>
                              <div className="flex flex-col">
                                <span className="whitespace-nowrap text-sm text-muted">
                                  {formatDate(version.created_at)}
                                </span>
                                <span className="text-xs text-muted">
                                  {version.author?.email ?? "—"} ·{" "}
                                  {version.actor_kind}
                                </span>
                              </div>
                            </Table.Cell>
                            <Table.Cell>
                              <div className="flex items-center justify-end gap-0.5">
                                <IconAction
                                  label="Compare with current"
                                  isDisabled={version.is_current}
                                  onPress={() => openCompare(version)}
                                >
                                  <GitCompare aria-hidden className="size-4" />
                                </IconAction>
                                <IconAction
                                  label="Set current"
                                  isDisabled={version.is_current || setCurrent.isPending}
                                  onPress={() => openSetCurrent(version)}
                                >
                                  <Check aria-hidden className="size-4" />
                                </IconAction>
                                <IconAction
                                  label="Roll out to bound pages"
                                  isDisabled={
                                    dirty ||
                                    usagesTotal === 0 ||
                                    rolloutActive ||
                                    createRollout.isPending
                                  }
                                  onPress={() => openRollout(version)}
                                >
                                  <Upload aria-hidden className="size-4" />
                                </IconAction>
                              </div>
                            </Table.Cell>
                          </Table.Row>
                        ))}
                      </Table.Body>
                    </Table.Content>
                  </Table.ScrollContainer>
                </Table>
              ) : null}

              {!versionsQuery.isPending && !versionsQuery.error && versions.length === 0 ? (
                <p className="text-sm text-muted">No versions yet.</p>
              ) : null}

              {versionPages > 1 ? (
                <Pagination>
                  <Pagination.Summary>
                    Showing {firstVersion}–{lastVersion} of {versionsTotal} versions
                  </Pagination.Summary>
                  <Pagination.Content>
                    <Pagination.Item>
                      <Pagination.Previous
                        isDisabled={versionPage === 1}
                        onPress={() =>
                          setVersionPage((current) => Math.max(1, current - 1))
                        }
                      >
                        <Pagination.PreviousIcon />
                        <span>Previous</span>
                      </Pagination.Previous>
                    </Pagination.Item>
                    <Pagination.Item>
                      <Pagination.Next
                        isDisabled={versionPage === versionPages}
                        onPress={() =>
                          setVersionPage((current) =>
                            Math.min(versionPages, current + 1),
                          )
                        }
                      >
                        <span>Next</span>
                        <Pagination.NextIcon />
                      </Pagination.Next>
                    </Pagination.Item>
                  </Pagination.Content>
                </Pagination>
              ) : null}

              {rolloutID ? (
                <p className="text-sm text-muted">
                  Roll-out:{" "}
                  {rollout.data
                    ? `${rollout.data.processed} / ${rollout.data.total} updated · ${rollout.data.skipped} skipped · ${rollout.data.status}`
                    : "waiting for the worker…"}
                </p>
              ) : null}
              <FormError>{rolloutError}</FormError>
              {rollout.data?.error ? (
                <FormError>{rollout.data.error}</FormError>
              ) : null}
            </Card.Content>
          </Card>
        </Tabs.Panel>
      </Tabs>

      <Modal.Backdrop isOpen={deleteState.isOpen} onOpenChange={deleteState.setOpen}>
        <Modal.Container>
          <Modal.Dialog className="sm:max-w-md">
            <Modal.CloseTrigger />
            <Modal.Header>
              <Modal.Heading>Delete this template?</Modal.Heading>
              <p className="mt-1.5 text-sm text-muted">
                “{template.name}” and every version are removed permanently.
              </p>
            </Modal.Header>
            <Modal.Body>
              <FormError>{deleteError}</FormError>
              <div className="flex justify-end gap-2">
                <Button slot="close" variant="secondary">
                  Cancel
                </Button>
                <Button
                  isDisabled={remove.isPending}
                  variant="danger"
                  onPress={confirmDelete}
                >
                  {remove.isPending ? "Deleting…" : "Delete template"}
                </Button>
              </div>
            </Modal.Body>
          </Modal.Dialog>
        </Modal.Container>
      </Modal.Backdrop>

      <Modal.Backdrop isOpen={currentState.isOpen} onOpenChange={currentState.setOpen}>
        <Modal.Container>
          <Modal.Dialog className="sm:max-w-md">
            <Modal.CloseTrigger />
            <Modal.Header>
              <Modal.Heading>Make this version current?</Modal.Heading>
              <p className="mt-1.5 text-sm text-muted">
                {pendingCurrent
                  ? versionLabel(pendingCurrent.name, pendingCurrent.id)
                  : "The selected version"}{" "}
                becomes the version new pages pin. Existing pages are unchanged
                until you roll it out.
              </p>
            </Modal.Header>
            <Modal.Body>
              <FormError>{currentError}</FormError>
              <div className="flex justify-end gap-2">
                <Button slot="close" variant="secondary">
                  Cancel
                </Button>
                <Button isDisabled={setCurrent.isPending} onPress={confirmSetCurrent}>
                  {setCurrent.isPending ? "Switching…" : "Set current"}
                </Button>
              </div>
            </Modal.Body>
          </Modal.Dialog>
        </Modal.Container>
      </Modal.Backdrop>

      <Modal.Backdrop isOpen={rolloutState.isOpen} onOpenChange={rolloutState.setOpen}>
        <Modal.Container>
          <Modal.Dialog className="sm:max-w-md">
            <Modal.CloseTrigger />
            <Modal.Header>
              <Modal.Heading>Roll out this version?</Modal.Heading>
              <p className="mt-1.5 text-sm text-muted">
                {pendingRollout
                  ? versionLabel(pendingRollout.name, pendingRollout.id)
                  : "The selected version"}{" "}
                is pinned on every version of {usagesTotal} page
                {usagesTotal === 1 ? "" : "s"}. Published pages change immediately;
                open editors get a conflict. Removed slots keep their content in
                the inactive pool.
              </p>
            </Modal.Header>
            <Modal.Body>
              <FormError>{rolloutError}</FormError>
              <div className="flex justify-end gap-2">
                <Button slot="close" variant="secondary">
                  Cancel
                </Button>
                <Button
                  isDisabled={createRollout.isPending}
                  onPress={confirmRollout}
                >
                  {createRollout.isPending ? "Queuing…" : "Roll out"}
                </Button>
              </div>
            </Modal.Body>
          </Modal.Dialog>
        </Modal.Container>
      </Modal.Backdrop>

      <Modal.Backdrop
        isOpen={compareState.isOpen}
        onOpenChange={(open) => {
          compareState.setOpen(open);
          if (!open) {
            setCompareID(null);
          }
        }}
      >
        <Modal.Container>
          <Modal.Dialog className="sm:max-w-2xl">
            <Modal.CloseTrigger />
            <Modal.Header>
              <Modal.Heading>
                What changes: current →{" "}
                {compareVersion
                  ? versionLabel(compareVersion.name, compareVersion.id)
                  : "selected version"}
              </Modal.Heading>
              <p className="mt-1.5 text-sm text-muted">
                Slot order and types are compared by `slot_id`. Content for removed
                slots stays in the inactive pool; restored slots bring it back.
              </p>
            </Modal.Header>
            <Modal.Body>
              {compareQuery.isPending ? (
                <p className="text-sm text-muted" role="status">
                  Loading version…
                </p>
              ) : null}
              {compareQuery.error ? (
                <FormError>Could not load the version. Try again.</FormError>
              ) : null}
              {diff ? <TemplateDiffView diff={diff} /> : null}
            </Modal.Body>
          </Modal.Dialog>
        </Modal.Container>
      </Modal.Backdrop>
    </div>
  );
}

function TemplateDiffView({ diff }: { diff: TemplateDiff }) {
  const unchanged =
    diff.layout === null &&
    diff.added.length === 0 &&
    diff.removed.length === 0 &&
    diff.typeChanged.length === 0 &&
    diff.labelChanged.length === 0 &&
    diff.moved.length === 0;

  if (unchanged) {
    return <p className="text-sm text-muted">No structural changes.</p>;
  }

  return (
    <div className="flex max-h-[60vh] flex-col gap-4 overflow-auto text-sm">
      {diff.layout ? (
        <DiffSection title="Layout">
          <li>
            {diff.layout.from} → {diff.layout.to}
          </li>
        </DiffSection>
      ) : null}
      {diff.added.length > 0 ? (
        <DiffSection title="Added slots">
          {diff.added.map((slot) => (
            <li key={slot.slot_id}>
              {slotLabel(slot)} <span className="text-muted">({slot.type})</span>
            </li>
          ))}
        </DiffSection>
      ) : null}
      {diff.removed.length > 0 ? (
        <DiffSection title="Removed slots">
          {diff.removed.map((slot) => (
            <li key={slot.slot_id}>
              {slotLabel(slot)} <span className="text-muted">({slot.type})</span>
            </li>
          ))}
        </DiffSection>
      ) : null}
      {diff.typeChanged.length > 0 ? (
        <DiffSection title="Type changed">
          {diff.typeChanged.map((change) => (
            <li key={change.slot.slot_id}>
              {slotLabel(change.slot)}: {change.from} → {change.to}
            </li>
          ))}
        </DiffSection>
      ) : null}
      {diff.labelChanged.length > 0 ? (
        <DiffSection title="Label changed">
          {diff.labelChanged.map((change) => (
            <li key={change.slot.slot_id}>
              {change.from || change.slot.type} → {change.to || change.slot.type}
            </li>
          ))}
        </DiffSection>
      ) : null}
      {diff.moved.length > 0 ? (
        <DiffSection title="Moved slots">
          {diff.moved.map((change) => (
            <li key={change.slot.slot_id}>
              {slotLabel(change.slot)}: position {change.from + 1} →{" "}
              {change.to + 1}
            </li>
          ))}
        </DiffSection>
      ) : null}
    </div>
  );
}

function DiffSection({
  title,
  children,
}: {
  title: string;
  children: ReactNode;
}) {
  return (
    <section className="flex flex-col gap-1.5">
      <h3 className="font-medium text-foreground">{title}</h3>
      <ul className="list-inside list-disc text-muted">{children}</ul>
    </section>
  );
}

function IconAction({
  label,
  isDisabled = false,
  onPress,
  children,
}: {
  label: string;
  isDisabled?: boolean;
  onPress: () => void;
  children: ReactNode;
}) {
  return (
    <Tooltip delay={0}>
      <Button
        isIconOnly
        aria-label={label}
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

function cloneSlots(blocks: PageTemplateBlock[]): PageTemplateBlock[] {
  return blocks.map((block) => ({ ...block, label: block.label ?? "" }));
}

function layoutsFor(
  current: string,
  available: Array<{ name: string; title: string }>,
): Array<{ name: string; title: string }> {
  if (current === "") {
    return available;
  }
  if (available.some((layout) => layout.name === current)) {
    return available;
  }
  if (available.length === 0) {
    return [{ name: current, title: layoutTitle(current) }];
  }
  return [...available, { name: current, title: `${layoutTitle(current)} (not available)` }];
}

function layoutTitle(name: string): string {
  return name.charAt(0).toUpperCase() + name.slice(1);
}

function versionLabel(name: string, id: string): string {
  return name.trim() || `Version ${id.slice(0, 8)}`;
}

function slotLabel(slot: PageTemplateBlock): string {
  return slot.label?.trim() || slot.type;
}

function sameTemplate(left: TemplateDraft, right: TemplateDraft): boolean {
  return (
    left.name === right.name &&
    left.versionName === right.versionName &&
    left.layout === right.layout &&
    JSON.stringify(left.blocks) === JSON.stringify(right.blocks)
  );
}

const dateFormat = new Intl.DateTimeFormat(undefined, {
  dateStyle: "medium",
  timeStyle: "short",
});

function formatDate(value: string): string {
  return dateFormat.format(new Date(value));
}

function templateErrorMessage(cause: unknown): string {
  if (cause instanceof ApiError) {
    switch (cause.code) {
      case "name_taken":
        return "A template with this name already exists.";
      case "invalid_name":
        return "The template name is required and at most 120 characters.";
      case "invalid_version_name":
        return "The version name is at most 500 characters.";
      case "invalid_layout":
        return "The layout is not available in this theme.";
      case "forbidden":
        return "You do not have permission to change templates.";
      case "template_in_use":
        return "The template is used by a page. Delete those pages first.";
      case "rollout_in_progress":
        return "Another roll-out for this template is already running.";
      case "validation_failed":
        return "The slots are not valid.";
      default:
        return cause.message;
    }
  }

  return "Could not save the template. Try again.";
}
