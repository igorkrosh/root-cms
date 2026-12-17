import { Form, Link, useForm, usePage } from '@inertiajs/react';
import { Button, Card, Input, Label, ListBox, Select, Tabs, TextArea, TextField } from '@heroui/react';
import { ExternalLink, Eye, EyeOff, Save, Upload } from 'lucide-react';
import type { FormEvent } from 'react';

import ArrayField from '@/components/pages/ArrayField';
import CreateVersionButton from '@/components/pages/CreateVersionButton';
import DeletePageButton from '@/components/pages/DeletePageButton';
import FileField from '@/components/pages/FileField';
import VersionList from '@/components/pages/VersionList';
import FormError from '@/components/FormError';
import { groupColor } from '@/shared/groupColors';
import type { GroupColor } from '@/shared/groupColors';
import type {
    List,
    Page,
    PageType,
    PageTypeVariable,
    PageTypeVersion,
    SharedProps,
    StoredFile,
    Version,
} from '@/shared/types';

const dateFormat = new Intl.DateTimeFormat(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
});

function formatDate(value: string): string {
    return dateFormat.format(new Date(value));
}

interface Props {
    siteID: string;
    page: Page;
    publishedVersion: Version | null;
    versions: List<Version>;
    version: Version | null;
    types: List<PageType>;
    typeVersions: List<PageTypeVersion>;
    typeVersion: PageTypeVersion | null;
    files: StoredFile[];
    canWrite: boolean;
    canPublish: boolean;
}

export default function Show({
    siteID,
    page,
    publishedVersion,
    versions,
    version,
    types,
    typeVersions,
    typeVersion,
    files,
    canWrite,
    canPublish,
}: Props) {
    const { panelSites } = usePage<SharedProps>().props;
    const site = panelSites?.find((item) => item.id === siteID);

    if (!version) {
        return (
            <div className="flex w-full flex-col gap-6">
                <div className="min-w-0 space-y-1">
                    <div className="flex flex-wrap items-center gap-2">
                        <h1 className="truncate text-2xl font-semibold tracking-tight">{page.title}</h1>
                        <PageStatusBadge status={page.status} />
                    </div>
                    <p className="text-sm text-muted">{page.path}</p>
                    <Link className="text-sm text-muted hover:text-foreground" href={`/sites/${siteID}/pages`}>
                        Pages
                    </Link>
                </div>
                <Card className="mx-auto w-full max-w-3xl">
                    <Card.Header>
                        <Card.Title>No versions yet</Card.Title>
                        <Card.Description>
                            This page has no content. Create a version to start editing.
                        </Card.Description>
                    </Card.Header>
                    {canWrite ? (
                        <Card.Content>
                            <CreateVersionButton pageID={page.id} siteID={siteID} />
                        </Card.Content>
                    ) : null}
                </Card>
            </div>
        );
    }

    return (
        <VersionEditor
            key={`${version.id}:${version.revision}`}
            canPublish={canPublish}
            canWrite={canWrite}
            page={page}
            publishedVersion={publishedVersion}
            publicHost={site?.host}
            siteID={siteID}
            types={types}
            typeVersion={typeVersion}
            typeVersions={typeVersions}
            files={files}
            version={version}
            versions={versions}
        />
    );
}

function VersionEditor({
    siteID,
    page,
    publishedVersion,
    versions,
    version,
    types,
    typeVersions,
    typeVersion,
    files,
    canWrite,
    canPublish,
    publicHost,
}: {
    siteID: string;
    page: Page;
    publishedVersion: Version | null;
    versions: List<Version>;
    version: Version;
    types: List<PageType>;
    typeVersions: List<PageTypeVersion>;
    typeVersion: PageTypeVersion | null;
    files: StoredFile[];
    canWrite: boolean;
    canPublish: boolean;
    publicHost?: string;
}) {
    const pageType = types.items.find((item) => item.id === page.type_id) ?? null;
    const form = useForm({
        title: version.title,
        seo: { ...version.seo },
        variables: { ...version.variables },
        name: version.name,
        comment: version.comment,
        revision: version.revision,
    });
    const pathForm = useForm({ path: page.path });
    const typeForm = useForm<{ type_id: string | null; type_version_id: string | null }>({
        type_id: page.type_id,
        type_version_id: page.type_version_id,
    });

    const typeChanged = typeForm.data.type_id !== page.type_id;

    const isPointer = page.published_version_id === version.id;
    const isLive = page.status === 'published' && isPointer;
    const publicURL = page.status === 'published' && publicHost ? `https://${publicHost}${page.path}` : null;

    function save(event?: FormEvent<HTMLFormElement>) {
        event?.preventDefault();
        form.transform((data) => ({
            ...data,
            variables: typeVersion
                ? Object.fromEntries(
                      typeVersion.variables.map((variable) => {
                          const value = data.variables[variable.key];
                          if (variable.type === 'array') {
                              return [variable.key, Array.isArray(value) ? value : []];
                          }

                          return [variable.key, typeof value === 'string' ? value : variable.default];
                      }),
                  )
                : {},
        }));
        form.put(`/sites/${siteID}/pages/${page.id}/versions/${version.id}`, { preserveScroll: true });
    }

    function saveType() {
        typeForm.patch(`/sites/${siteID}/pages/${page.id}`, { preserveScroll: true });
    }

    function renamePath(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        pathForm.patch(`/sites/${siteID}/pages/${page.id}`, { preserveScroll: true });
    }

    function renderVariable(variable: PageTypeVariable) {
        const raw = form.data.variables[variable.key];
        if (variable.type === 'array') {
            return (
                <ArrayField
                    key={variable.key}
                    errors={form.errors}
                    files={files}
                    isDisabled={!canWrite}
                    path={`variables.${variable.key}`}
                    siteID={siteID}
                    value={Array.isArray(raw) ? raw : []}
                    variable={variable}
                    onChange={(value) =>
                        form.setData('variables', {
                            ...form.data.variables,
                            [variable.key]: value,
                        })
                    }
                />
            );
        }
        if (variable.type === 'image' || variable.type === 'file') {
            return (
                <FileField
                    key={variable.key}
                    error={form.errors[`variables.${variable.key}`]}
                    extensions={variable.settings?.extensions ?? []}
                    files={files}
                    isDisabled={!canWrite}
                    kind={variable.type}
                    label={variable.label}
                    siteID={siteID}
                    value={typeof raw === 'string' ? raw : ''}
                    onChange={(value) =>
                        form.setData('variables', {
                            ...form.data.variables,
                            [variable.key]: value,
                        })
                    }
                />
            );
        }

        return (
            <TextField
                isDisabled={!canWrite}
                key={variable.key}
                value={typeof raw === 'string' ? raw : variable.default}
                variant="secondary"
                onChange={(value) =>
                    form.setData('variables', {
                        ...form.data.variables,
                        [variable.key]: value,
                    })
                }
            >
                <Label>{variable.label}</Label>
                <Input
                    max={variable.type === 'number' ? (variable.settings?.max ?? undefined) : undefined}
                    min={variable.type === 'number' ? (variable.settings?.min ?? undefined) : undefined}
                    placeholder={variable.type === 'number' ? undefined : variable.label}
                    step={variable.type === 'number' ? (variable.settings?.step ?? '1') : undefined}
                    type={variable.type === 'number' ? 'number' : 'text'}
                />
                <FormError>{form.errors[`variables.${variable.key}`]}</FormError>
            </TextField>
        );
    }

    const ungroupedVariables = (typeVersion?.variables ?? []).filter((variable) => variable.group === '');
    const groupBlocks: { group: string; variables: PageTypeVariable[] }[] = [];
    for (const variable of typeVersion?.variables ?? []) {
        if (variable.group === '') {
            continue;
        }
        const last = groupBlocks[groupBlocks.length - 1];
        if (last?.group === variable.group) {
            last.variables.push(variable);
        } else {
            groupBlocks.push({ group: variable.group, variables: [variable] });
        }
    }
    const groupColors = new Map<string, GroupColor>();
    for (const block of groupBlocks) {
        if (!groupColors.has(block.group)) {
            groupColors.set(block.group, groupColor(block.group));
        }
    }
    const contentNote = typeVersion ? (
        <>
            These fields belong to this version and render through the{' '}
            <code className="text-foreground">{typeVersion.layout}</code> layout
            {page.type_version_id ? ' of a pinned type version.' : ' of the active type version.'}
        </>
    ) : null;

    return (
        <div className="flex w-full flex-col gap-6">
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="min-w-0 space-y-1">
                    <div className="flex flex-wrap items-center gap-2">
                        <h1 className="truncate text-2xl font-semibold tracking-tight">
                            {form.data.title || page.title || 'Untitled page'}
                        </h1>
                        <PageStatusBadge status={page.status} />
                    </div>
                    <div className="flex flex-wrap items-center gap-2 text-sm text-muted">
                        <span>
                            Editing <span className="text-foreground">{form.data.name || 'Untitled version'}</span>
                        </span>
                        {isLive ? (
                            <span className="rounded-full bg-warning-soft px-2 py-0.5 text-xs font-medium text-warning-soft-foreground">
                                Live version
                            </span>
                        ) : null}
                        <span>· {page.path}</span>
                        <span>· {pageType ? `Type: ${pageType.name}` : 'No type'}</span>
                    </div>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    {publicURL ? (
                        <a
                            className="inline-flex items-center gap-2 rounded-lg px-3 py-2 text-sm text-muted transition-colors hover:bg-surface-secondary hover:text-foreground"
                            href={publicURL}
                            rel="noreferrer"
                            target="_blank"
                        >
                            <ExternalLink aria-hidden className="size-4" />
                            Open page
                        </a>
                    ) : null}
                    {canWrite ? <CreateVersionButton fromVersion={version} pageID={page.id} siteID={siteID} /> : null}
                    {canPublish && !isLive && !(page.status === 'hidden' && isPointer) ? (
                        <Form action={`/sites/${siteID}/pages/${page.id}/publish`} method="post">
                            {({ processing }) => (
                                <>
                                    <input name="version_id" type="hidden" value={version.id} />
                                    <Button isDisabled={processing || form.isDirty} type="submit" variant="secondary">
                                        <Upload aria-hidden className="size-4" />
                                        {processing ? 'Publishing…' : 'Roll out this version'}
                                    </Button>
                                </>
                            )}
                        </Form>
                    ) : null}
                    {canWrite ? (
                        <Button
                            isDisabled={form.processing || !form.isDirty || form.data.title.trim() === ''}
                            onPress={() => save()}
                        >
                            <Save aria-hidden className="size-4" />
                            {form.processing ? 'Saving…' : 'Save'}
                        </Button>
                    ) : null}
                </div>
            </div>

            {isLive ? (
                <Card className="border border-warning/40 bg-warning/5">
                    <Card.Header>
                        <Card.Title>This version is live</Card.Title>
                        <Card.Description>
                            Saving changes updates the public page immediately. Fork it first if you want to prepare
                            changes without touching the live site.
                        </Card.Description>
                    </Card.Header>
                </Card>
            ) : null}

            <FormError>{form.errors.revision}</FormError>

            <Tabs defaultSelectedKey="general">
                <Tabs.ListContainer className="self-start">
                    <Tabs.List aria-label="Page editor">
                        <Tabs.Tab id="general">
                            General
                            <Tabs.Indicator />
                        </Tabs.Tab>
                        <Tabs.Tab id="content">
                            Content
                            <Tabs.Indicator />
                        </Tabs.Tab>
                        <Tabs.Tab id="versions">
                            Versions
                            <Tabs.Indicator />
                        </Tabs.Tab>
                    </Tabs.List>
                </Tabs.ListContainer>

                <Tabs.Panel className="pt-4" id="general">
                    <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_300px]">
                        <div className="flex min-w-0 flex-col gap-6">
                            <Card>
                                <Card.Header>
                                    <Card.Title>Page type</Card.Title>
                                    <Card.Description>
                                        The type names the layout and the content fields the Content tab shows.
                                    </Card.Description>
                                </Card.Header>
                                <Card.Content className="flex flex-col gap-3">
                                    <Select
                                        isDisabled={!canWrite || typeForm.processing}
                                        placeholder="No type"
                                        value={typeForm.data.type_id ?? 'none'}
                                        variant="secondary"
                                        onChange={(value) => {
                                            const typeID = value === null || value === 'none' ? null : String(value);
                                            typeForm.setData({
                                                type_id: typeID,
                                                type_version_id: null,
                                            });
                                        }}
                                    >
                                        <Label>Type</Label>
                                        <Select.Trigger>
                                            <Select.Value />
                                            <Select.Indicator />
                                        </Select.Trigger>
                                        <Select.Popover>
                                            <ListBox>
                                                <ListBox.Item id="none" textValue="No type">
                                                    No type
                                                    <ListBox.ItemIndicator />
                                                </ListBox.Item>
                                                {types.items.map((type) => (
                                                    <ListBox.Item key={type.id} id={type.id} textValue={type.name}>
                                                        {type.name}
                                                        <ListBox.ItemIndicator />
                                                    </ListBox.Item>
                                                ))}
                                            </ListBox>
                                        </Select.Popover>
                                    </Select>
                                    <FormError>{typeForm.errors.type_id}</FormError>

                                    {typeForm.data.type_id && !typeChanged && typeVersions.items.length > 0 ? (
                                        <>
                                            <Select
                                                isDisabled={!canWrite || typeForm.processing}
                                                placeholder="Follow active"
                                                value={typeForm.data.type_version_id ?? 'active'}
                                                variant="secondary"
                                                onChange={(value) =>
                                                    typeForm.setData(
                                                        'type_version_id',
                                                        value === null || value === 'active' ? null : String(value),
                                                    )
                                                }
                                            >
                                                <Label>Type version</Label>
                                                <Select.Trigger>
                                                    <Select.Value />
                                                    <Select.Indicator />
                                                </Select.Trigger>
                                                <Select.Popover>
                                                    <ListBox>
                                                        <ListBox.Item id="active" textValue="Follow active">
                                                            Follow active
                                                            <ListBox.ItemIndicator />
                                                        </ListBox.Item>
                                                        {typeVersions.items.map((item) => (
                                                            <ListBox.Item
                                                                key={item.id}
                                                                id={item.id}
                                                                textValue={`Version of ${formatDate(item.created_at)}`}
                                                            >
                                                                {formatDate(item.created_at)}
                                                                {item.id === pageType?.active_version_id
                                                                    ? ' · active'
                                                                    : ''}
                                                                <ListBox.ItemIndicator />
                                                            </ListBox.Item>
                                                        ))}
                                                    </ListBox>
                                                </Select.Popover>
                                            </Select>
                                            <FormError>{typeForm.errors.type_version_id}</FormError>
                                        </>
                                    ) : null}

                                    {typeChanged ? (
                                        <p className="text-sm text-muted">
                                            Save the new type first, then choose one of its versions.
                                        </p>
                                    ) : null}

                                    {canWrite && typeForm.isDirty ? (
                                        <div className="flex items-center gap-2">
                                            <Button
                                                isDisabled={typeForm.processing}
                                                size="sm"
                                                onPress={() => saveType()}
                                            >
                                                {typeForm.processing ? 'Saving…' : 'Save type'}
                                            </Button>
                                            <Button
                                                size="sm"
                                                type="button"
                                                variant="ghost"
                                                onPress={() => {
                                                    typeForm.setData({
                                                        type_id: page.type_id,
                                                        type_version_id: page.type_version_id,
                                                    });
                                                    typeForm.clearErrors();
                                                }}
                                            >
                                                Reset
                                            </Button>
                                        </div>
                                    ) : null}
                                    {types.items.length === 0 ? (
                                        <p className="text-sm text-muted">
                                            No types yet.{' '}
                                            <Link
                                                className="text-foreground underline"
                                                href={`/sites/${siteID}/page-types`}
                                            >
                                                Create one
                                            </Link>{' '}
                                            to add content fields.
                                        </p>
                                    ) : null}
                                </Card.Content>
                            </Card>

                            <Card>
                                <Card.Header>
                                    <Card.Title>Version</Card.Title>
                                    <Card.Description>
                                        The title and content belong to this version. The path belongs to the page.
                                    </Card.Description>
                                </Card.Header>
                                <Card.Content className="flex flex-col gap-4">
                                    <form className="flex flex-col gap-4" onSubmit={save}>
                                        <TextField
                                            isDisabled={!canWrite}
                                            isRequired
                                            value={form.data.name}
                                            variant="secondary"
                                            onChange={(name) => form.setData('name', name)}
                                        >
                                            <Label>Version name</Label>
                                            <Input placeholder="Before the redesign" />
                                            <FormError>{form.errors.name}</FormError>
                                        </TextField>

                                        <TextField
                                            isDisabled={!canWrite}
                                            isRequired
                                            value={form.data.title}
                                            variant="secondary"
                                            onChange={(title) => form.setData('title', title)}
                                        >
                                            <Label>Title</Label>
                                            <Input placeholder="About us" />
                                            <FormError>{form.errors.title}</FormError>
                                        </TextField>

                                        <TextField
                                            isDisabled={!canWrite}
                                            value={form.data.comment}
                                            variant="secondary"
                                            onChange={(comment) => form.setData('comment', comment)}
                                        >
                                            <Label>Comment</Label>
                                            <TextArea rows={2} placeholder="What changed and why" />
                                            <FormError>{form.errors.comment}</FormError>
                                        </TextField>
                                    </form>

                                    <form className="flex flex-col gap-2" onSubmit={renamePath}>
                                        <TextField
                                            isDisabled={!canWrite}
                                            isRequired
                                            value={pathForm.data.path}
                                            variant="secondary"
                                            onChange={(value) => pathForm.setData('path', value)}
                                        >
                                            <Label>Path</Label>
                                            <Input placeholder="/about" />
                                            <FormError>{pathForm.errors.path}</FormError>
                                        </TextField>
                                        {canWrite && pathForm.data.path !== page.path ? (
                                            <div className="flex items-center gap-2">
                                                <Button
                                                    isDisabled={pathForm.processing || pathForm.data.path.trim() === ''}
                                                    size="sm"
                                                    type="submit"
                                                    variant="secondary"
                                                >
                                                    {pathForm.processing ? 'Renaming…' : 'Change path'}
                                                </Button>
                                                <Button
                                                    size="sm"
                                                    type="button"
                                                    variant="ghost"
                                                    onPress={() => {
                                                        pathForm.setData('path', page.path);
                                                        pathForm.clearErrors();
                                                    }}
                                                >
                                                    Reset
                                                </Button>
                                            </div>
                                        ) : null}
                                    </form>
                                </Card.Content>
                            </Card>

                            <Card>
                                <Card.Header>
                                    <Card.Title>SEO</Card.Title>
                                    <Card.Description>
                                        The rolled-out version defines the head of the public page.
                                    </Card.Description>
                                </Card.Header>
                                <Card.Content className="flex flex-col gap-4">
                                    <TextField
                                        isDisabled={!canWrite}
                                        value={form.data.seo.title}
                                        variant="secondary"
                                        onChange={(title) => form.setData('seo', { ...form.data.seo, title })}
                                    >
                                        <Label>Title override</Label>
                                        <Input placeholder="About us" />
                                    </TextField>
                                    <TextField
                                        isDisabled={!canWrite}
                                        value={form.data.seo.description}
                                        variant="secondary"
                                        onChange={(description) =>
                                            form.setData('seo', { ...form.data.seo, description })
                                        }
                                    >
                                        <Label>Meta description</Label>
                                        <TextArea rows={3} />
                                    </TextField>
                                </Card.Content>
                            </Card>
                        </div>

                        <div className="flex min-w-0 flex-col gap-6">
                            <Card>
                                <Card.Header>
                                    <Card.Title>Page status</Card.Title>
                                    <Card.Description>{pageStatusDescription(page.status)}</Card.Description>
                                </Card.Header>
                                <Card.Content className="flex flex-col gap-3 text-sm text-muted">
                                    <p>
                                        Live version:{' '}
                                        <span className="text-foreground">
                                            {publishedVersion?.name ?? publishedVersion?.title ?? 'none'}
                                        </span>
                                    </p>
                                    {!canWrite && !canPublish ? <p>You can read this page but not change it.</p> : null}
                                    {canPublish && page.status === 'published' ? (
                                        <Form action={`/sites/${siteID}/pages/${page.id}/hide`} method="post">
                                            {({ processing }) => (
                                                <Button
                                                    isDisabled={processing}
                                                    size="sm"
                                                    type="submit"
                                                    variant="secondary"
                                                >
                                                    <EyeOff aria-hidden className="size-4" />
                                                    {processing ? 'Hiding…' : 'Hide page'}
                                                </Button>
                                            )}
                                        </Form>
                                    ) : null}
                                    {canPublish && page.status === 'hidden' && page.published_version_id ? (
                                        <Form action={`/sites/${siteID}/pages/${page.id}/publish`} method="post">
                                            {({ processing }) => (
                                                <>
                                                    <input
                                                        name="version_id"
                                                        type="hidden"
                                                        value={page.published_version_id ?? ''}
                                                    />
                                                    <Button
                                                        isDisabled={processing}
                                                        size="sm"
                                                        type="submit"
                                                        variant="secondary"
                                                    >
                                                        <Eye aria-hidden className="size-4" />
                                                        {processing ? 'Showing…' : 'Show page'}
                                                    </Button>
                                                </>
                                            )}
                                        </Form>
                                    ) : null}
                                </Card.Content>
                            </Card>

                            {canWrite ? (
                                <Card className="border border-danger/40 bg-danger/5">
                                    <Card.Header>
                                        <Card.Title className="text-danger">Danger zone</Card.Title>
                                        <Card.Description>
                                            Deleting the page removes every version and the public URL.
                                        </Card.Description>
                                    </Card.Header>
                                    <Card.Content>
                                        <DeletePageButton page={page} siteID={siteID} />
                                    </Card.Content>
                                </Card>
                            ) : null}
                        </div>
                    </div>
                </Tabs.Panel>

                <Tabs.Panel className="pt-4" id="content">
                    {typeVersion ? (
                        typeVersion.variables.length === 0 ? (
                            <Card>
                                <Card.Header>
                                    <Card.Title>{pageType?.name ?? 'Page'} content</Card.Title>
                                    <Card.Description>{contentNote}</Card.Description>
                                </Card.Header>
                                <Card.Content>
                                    <p className="text-sm text-muted">This type defines no fields.</p>
                                </Card.Content>
                            </Card>
                        ) : (
                            <div className="flex flex-col gap-4">
                                {ungroupedVariables.length === 0 ? (
                                    <div className="space-y-1">
                                        <h2 className="text-lg font-semibold tracking-tight">
                                            {pageType?.name ?? 'Page'} content
                                        </h2>
                                        <p className="text-sm text-muted">{contentNote}</p>
                                    </div>
                                ) : (
                                    <Card>
                                        <Card.Header>
                                            <Card.Title>{pageType?.name ?? 'Page'} content</Card.Title>
                                            <Card.Description>{contentNote}</Card.Description>
                                        </Card.Header>
                                        <Card.Content className="flex flex-col gap-4">
                                            {ungroupedVariables.map((variable) => renderVariable(variable))}
                                        </Card.Content>
                                    </Card>
                                )}
                                {groupBlocks.map((block) => {
                                    const color = groupColors.get(block.group);
                                    return (
                                        <Card
                                            key={`${block.group}-${block.variables[0].key}`}
                                            className={`shadow-none ${color?.section ?? ''}`}
                                        >
                                            <Card.Header>
                                                <Card.Title>{block.group}</Card.Title>
                                            </Card.Header>
                                            <Card.Content className="flex flex-col gap-4">
                                                {block.variables.map((variable) => renderVariable(variable))}
                                            </Card.Content>
                                        </Card>
                                    );
                                })}
                            </div>
                        )
                    ) : (
                        <Card>
                            <Card.Header>
                                <Card.Title>No page type</Card.Title>
                                <Card.Description>
                                    Pick a type in the General tab to get its fields here.
                                </Card.Description>
                            </Card.Header>
                        </Card>
                    )}
                </Tabs.Panel>

                <Tabs.Panel className="flex flex-col gap-6 pt-4" id="versions">
                    <VersionList
                        activeVersionID={version.id}
                        canPublish={canPublish}
                        canWrite={canWrite}
                        pageID={page.id}
                        pageStatus={page.status}
                        publishedVersionID={page.published_version_id}
                        siteID={siteID}
                        versions={versions}
                    />
                </Tabs.Panel>
            </Tabs>
        </div>
    );
}

function PageStatusBadge({ status }: { status: Page['status'] }) {
    switch (status) {
        case 'published':
            return (
                <span className="rounded-full bg-success-soft px-2 py-0.5 text-xs font-medium text-success-soft-foreground">
                    Published
                </span>
            );
        case 'hidden':
            return (
                <span className="rounded-full bg-warning-soft px-2 py-0.5 text-xs font-medium text-warning-soft-foreground">
                    Hidden
                </span>
            );
        default:
            return <span className="rounded-full bg-default px-2 py-0.5 text-xs font-medium text-muted">Draft</span>;
    }
}

function pageStatusDescription(status: Page['status']): string {
    switch (status) {
        case 'published':
            return 'The page is live and rolls out one version at its public path.';
        case 'hidden':
            return 'The page answers 404 publicly. The last live version is kept, so showing it again is instant.';
        default:
            return 'The page has never been published. Nothing is public yet.';
    }
}
