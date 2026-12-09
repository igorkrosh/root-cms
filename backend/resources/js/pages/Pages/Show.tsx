import { Form, Link, useForm, usePage } from '@inertiajs/react';
import { Button, Card, Input, Label, Tabs, TextArea, TextField } from '@heroui/react';
import { ExternalLink, Eye, EyeOff, Save, Upload } from 'lucide-react';
import type { FormEvent } from 'react';

import CreateVersionButton from '@/components/pages/CreateVersionButton';
import DeletePageButton from '@/components/pages/DeletePageButton';
import VersionList from '@/components/pages/VersionList';
import FormError from '@/components/FormError';
import type { List, Page, SharedProps, Version } from '@/shared/types';

interface Props {
    siteID: string;
    page: Page;
    publishedVersion: Version | null;
    versions: List<Version>;
    version: Version | null;
    canWrite: boolean;
    canPublish: boolean;
}

export default function Show({ siteID, page, publishedVersion, versions, version, canWrite, canPublish }: Props) {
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
    canWrite,
    canPublish,
    publicHost,
}: {
    siteID: string;
    page: Page;
    publishedVersion: Version | null;
    versions: List<Version>;
    version: Version;
    canWrite: boolean;
    canPublish: boolean;
    publicHost?: string;
}) {
    const form = useForm({
        title: version.title,
        seo: { ...version.seo },
        name: version.name,
        revision: version.revision,
    });
    const pathForm = useForm({ path: page.path });

    const isPointer = page.published_version_id === version.id;
    const isLive = page.status === 'published' && isPointer;
    const publicURL = page.status === 'published' && publicHost ? `https://${publicHost}${page.path}` : null;

    function save(event?: FormEvent<HTMLFormElement>) {
        event?.preventDefault();
        form.put(`/sites/${siteID}/pages/${page.id}/versions/${version.id}`, { preserveScroll: true });
    }

    function renamePath(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        pathForm.patch(`/sites/${siteID}/pages/${page.id}`, { preserveScroll: true });
    }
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
                    <Card>
                        <Card.Header>
                            <Card.Title>Content</Card.Title>
                            <Card.Description>
                                Block editing arrives with the page template system. This version keeps its title and
                                SEO until then.
                            </Card.Description>
                        </Card.Header>
                    </Card>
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
