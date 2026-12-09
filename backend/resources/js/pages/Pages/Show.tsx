import { Form, Link, useForm, usePage } from '@inertiajs/react';
import { Button, Card, Input, Label, TextField } from '@heroui/react';
import { Trash2 } from 'lucide-react';
import type { FormEvent } from 'react';
import FormError from '../../components/FormError';

interface SEO {
    title: string;
    description: string;
}

interface Version {
    id: string;
    page_id: string;
    title: string;
    seo: SEO;
    name: string;
    revision: number;
    forked_from_version_id: string | null;
    updated_at: string;
}

interface Page {
    id: string;
    path: string;
    title: string;
    status: 'draft' | 'published' | 'hidden';
    published_version_id: string | null;
}

interface Props {
    siteID: string;
    page: Page;
    publishedVersion: Version | null;
    versions: {
        items: Version[];
        total: number;
    };
    version: Version | null;
    canWrite: boolean;
    canPublish: boolean;
}

const statusLabels: Record<Page['status'], string> = {
    draft: 'Draft',
    published: 'Published',
    hidden: 'Hidden',
};

export default function Show({ siteID, page, publishedVersion, versions, version, canWrite, canPublish }: Props) {
    const { errors } = usePage<{ [key: string]: unknown; errors?: Record<string, string> }>().props;
    const messages = Object.values(errors ?? {}).filter(Boolean);
    const base = `/sites/${siteID}/pages/${page.id}`;

    return (
        <div className="flex flex-col gap-6">
            <div className="space-y-1">
                <Link className="text-sm text-muted hover:text-foreground" href={`/sites/${siteID}/pages`}>
                    Pages
                </Link>
                <div className="flex flex-wrap items-center gap-3">
                    <h1 className="text-2xl font-semibold tracking-tight">{page.title}</h1>
                    <span className="rounded-full bg-surface-secondary px-2 py-0.5 text-xs text-muted">
                        {statusLabels[page.status]}
                    </span>
                </div>
                <p className="text-sm text-muted">{page.path}</p>
                {publishedVersion ? (
                    <p className="text-xs text-muted">Published: {publishedVersion.name || publishedVersion.title}</p>
                ) : null}
            </div>

            {messages.length > 0 ? (
                <Card className="border border-danger/40 bg-danger/5">
                    <Card.Content>
                        <ul className="flex list-disc flex-col gap-1 pl-5 text-sm text-danger">
                            {messages.map((message, index) => (
                                <li key={index}>{message}</li>
                            ))}
                        </ul>
                    </Card.Content>
                </Card>
            ) : null}

            {canWrite ? (
                <Card>
                    <Card.Header>
                        <Card.Title>Path</Card.Title>
                    </Card.Header>
                    <Card.Content>
                        <Form action={base} className="flex flex-col gap-4" method="patch">
                            {({ errors: fieldErrors, processing }) => (
                                <>
                                    <TextField isRequired name="path" variant="secondary">
                                        <Label>Public path</Label>
                                        <Input defaultValue={page.path} placeholder="/about" />
                                        <FormError>{fieldErrors.path}</FormError>
                                    </TextField>
                                    <div className="flex justify-end">
                                        <Button isDisabled={processing} type="submit">
                                            {processing ? 'Saving…' : 'Save path'}
                                        </Button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </Card.Content>
                </Card>
            ) : null}

            <Card>
                <Card.Header>
                    <Card.Title>Versions</Card.Title>
                    <Card.Description>
                        Editing the published version changes the public page immediately.
                    </Card.Description>
                </Card.Header>
                <Card.Content className="flex flex-col gap-4">
                    <ul className="flex flex-col divide-y divide-border">
                        {versions.items.map((item) => {
                            const selected = item.id === version?.id;
                            const published = item.id === page.published_version_id;

                            return (
                                <li key={item.id} className="flex items-center gap-3 py-2">
                                    <Link className="min-w-0 flex-1" href={`${base}?version=${item.id}`}>
                                        <span className="block truncate text-sm text-foreground">
                                            {item.name || item.title}
                                        </span>
                                        <span className="block truncate text-xs text-muted">
                                            {item.title} · revision {item.revision}
                                        </span>
                                    </Link>
                                    {published ? (
                                        <span className="rounded-full bg-accent-soft px-2 py-0.5 text-xs font-medium text-accent-soft-foreground">
                                            Published
                                        </span>
                                    ) : null}
                                    {selected ? <span className="text-xs text-muted">Editing</span> : null}
                                </li>
                            );
                        })}
                    </ul>

                    {canWrite ? (
                        <div className="flex flex-wrap gap-2">
                            <Form action={`${base}/versions`} method="post">
                                {({ processing }) => (
                                    <>
                                        <input name="title" type="hidden" value={version?.title ?? page.title} />
                                        <input name="name" type="hidden" value="New version" />
                                        <Button isDisabled={processing} size="sm" type="submit" variant="secondary">
                                            New version
                                        </Button>
                                    </>
                                )}
                            </Form>

                            {version ? (
                                <Form action={`${base}/versions`} method="post">
                                    {({ processing }) => (
                                        <>
                                            <input name="from_version_id" type="hidden" value={version.id} />
                                            <Button isDisabled={processing} size="sm" type="submit" variant="secondary">
                                                Fork this version
                                            </Button>
                                        </>
                                    )}
                                </Form>
                            ) : null}
                        </div>
                    ) : null}
                </Card.Content>
            </Card>

            {version ? (
                <VersionEditor
                    key={`${version.id}:${version.revision}`}
                    base={base}
                    version={version}
                    published={version.id === page.published_version_id}
                    pagePublished={page.status === 'published'}
                    canWrite={canWrite}
                    canPublish={canPublish}
                />
            ) : (
                <Card>
                    <Card.Header>
                        <Card.Title>No version to edit</Card.Title>
                        <Card.Description>Create a version to write the page.</Card.Description>
                    </Card.Header>
                </Card>
            )}

            {canWrite ? (
                <Card className="border border-danger/40 bg-danger/5">
                    <Card.Header>
                        <Card.Title className="text-danger">Danger zone</Card.Title>
                        <Card.Description>
                            Deleting the page removes every version. This cannot be undone.
                        </Card.Description>
                    </Card.Header>
                    <Card.Content>
                        <Form
                            action={base}
                            method="delete"
                            onSubmit={(event) => {
                                if (!window.confirm(`Delete ${page.title}? This cannot be undone.`)) {
                                    event.preventDefault();
                                }
                            }}
                        >
                            {({ processing }) => (
                                <Button isDisabled={processing} type="submit" variant="danger">
                                    {processing ? 'Deleting…' : 'Delete page'}
                                </Button>
                            )}
                        </Form>
                    </Card.Content>
                </Card>
            ) : null}
        </div>
    );
}

function VersionEditor({
    base,
    version,
    published,
    pagePublished,
    canWrite,
    canPublish,
}: {
    base: string;
    version: Version;
    published: boolean;
    pagePublished: boolean;
    canWrite: boolean;
    canPublish: boolean;
}) {
    const form = useForm({
        title: version.title,
        seo: { ...version.seo },
        name: version.name,
        revision: version.revision,
    });
    const errors = form.errors as Record<string, string | undefined>;

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        form.put(`${base}/versions/${version.id}`, { preserveScroll: true });
    }

    return (
        <Card>
            <Card.Header>
                <Card.Title>Edit version</Card.Title>
                <Card.Description>
                    {version.name || version.title} · revision {version.revision}
                    {published ? ' · this is the published version' : ''}
                </Card.Description>
            </Card.Header>
            <Card.Content className="flex flex-col gap-5">
                <form className="flex flex-col gap-4" onSubmit={submit}>
                    <label className="flex flex-col gap-1.5 text-sm">
                        <span className="font-medium">Title</span>
                        <input
                            className={inputClass}
                            value={form.data.title}
                            onChange={(event) => form.setData('title', event.target.value)}
                        />
                        <FormError>{form.errors.title}</FormError>
                    </label>

                    <label className="flex flex-col gap-1.5 text-sm">
                        <span className="font-medium">Version name</span>
                        <input
                            className={inputClass}
                            placeholder="Optional editor label"
                            value={form.data.name}
                            onChange={(event) => form.setData('name', event.target.value)}
                        />
                        <FormError>{form.errors.name}</FormError>
                    </label>

                    <div className="grid gap-4 sm:grid-cols-2">
                        <label className="flex flex-col gap-1.5 text-sm">
                            <span className="font-medium">SEO title</span>
                            <input
                                className={inputClass}
                                value={form.data.seo.title}
                                onChange={(event) =>
                                    form.setData('seo', { ...form.data.seo, title: event.target.value })
                                }
                            />
                            <FormError>{errors['seo.title']}</FormError>
                        </label>

                        <label className="flex flex-col gap-1.5 text-sm">
                            <span className="font-medium">SEO description</span>
                            <input
                                className={inputClass}
                                value={form.data.seo.description}
                                onChange={(event) =>
                                    form.setData('seo', { ...form.data.seo, description: event.target.value })
                                }
                            />
                            <FormError>{errors['seo.description']}</FormError>
                        </label>
                    </div>

                    {canWrite ? (
                        <div className="flex justify-end">
                            <Button isDisabled={form.processing} type="submit">
                                {form.processing ? 'Saving…' : 'Save version'}
                            </Button>
                        </div>
                    ) : null}
                </form>

                <div className="flex flex-wrap items-center gap-2 border-t border-border pt-4">
                    {canPublish && !published ? (
                        <Form action={`${base}/publish`} method="post">
                            {({ processing }) => (
                                <>
                                    <input name="version_id" type="hidden" value={version.id} />
                                    <Button isDisabled={processing} size="sm" type="submit">
                                        {processing ? 'Publishing…' : 'Publish this version'}
                                    </Button>
                                </>
                            )}
                        </Form>
                    ) : null}

                    {canPublish && pagePublished ? (
                        <Form action={`${base}/hide`} method="post">
                            {({ processing }) => (
                                <Button isDisabled={processing} size="sm" type="submit" variant="secondary">
                                    {processing ? 'Hiding…' : 'Hide page'}
                                </Button>
                            )}
                        </Form>
                    ) : null}

                    {canWrite && !published ? (
                        <Form
                            action={`${base}/versions/${version.id}`}
                            method="delete"
                            onSubmit={(event) => {
                                if (!window.confirm('Delete this version?')) {
                                    event.preventDefault();
                                }
                            }}
                        >
                            {({ processing }) => (
                                <Button
                                    className="text-danger"
                                    isDisabled={processing}
                                    size="sm"
                                    type="submit"
                                    variant="ghost"
                                >
                                    <Trash2 aria-hidden className="size-4" />
                                    {processing ? 'Deleting…' : 'Delete version'}
                                </Button>
                            )}
                        </Form>
                    ) : null}
                </div>
            </Card.Content>
        </Card>
    );
}

const inputClass =
    'w-full rounded-md border border-border bg-surface px-3 py-2 text-sm text-foreground outline-none focus:border-accent';
