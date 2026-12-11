import { useForm } from '@inertiajs/react';
import { Button, Card, Tabs } from '@heroui/react';
import { Save } from 'lucide-react';
import type { FormEvent } from 'react';

import DeleteTypeButton from '@/components/page-types/DeleteTypeButton';
import TypeForm, { type TypeFormData } from '@/components/page-types/TypeForm';
import TypeVersionList from '@/components/page-types/TypeVersionList';
import TypeVersionNotes from '@/components/page-types/TypeVersionNotes';
import type { List, PageType, PageTypeLayout, PageTypeVersion } from '@/shared/types';

interface Props {
    siteID: string;
    type: PageType;
    versions: List<PageTypeVersion>;
    version: PageTypeVersion | null;
    layouts: List<PageTypeLayout>;
    canManage: boolean;
}

const dateFormat = new Intl.DateTimeFormat(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
});

export default function Show({ siteID, type, versions, version, layouts, canManage }: Props) {
    if (!version) {
        return (
            <div className="flex w-full flex-col gap-6">
                <h1 className="text-2xl font-semibold tracking-tight">{type.name}</h1>
                <Card>
                    <Card.Header>
                        <Card.Title>No versions yet</Card.Title>
                        <Card.Description>This type has no structure to edit.</Card.Description>
                    </Card.Header>
                </Card>
            </div>
        );
    }

    return (
        <TypeEditor
            key={`${version.id}:${version.revision}`}
            canManage={canManage}
            layouts={layouts}
            siteID={siteID}
            type={type}
            version={version}
            versions={versions}
        />
    );
}

function TypeEditor({
    siteID,
    type,
    versions,
    version,
    layouts,
    canManage,
}: {
    siteID: string;
    type: PageType;
    versions: List<PageTypeVersion>;
    version: PageTypeVersion;
    layouts: List<PageTypeLayout>;
    canManage: boolean;
}) {
    const form = useForm<TypeFormData>({
        name: type.name,
        versionName: version.name,
        comment: version.comment,
        layout: version.layout,
        variables: version.variables,
        revision: version.revision,
    });

    const active = version.id === type.active_version_id;

    function save() {
        if (active) {
            form.transform((data) => ({
                name: data.name,
                version_name: data.versionName,
                comment: data.comment,
                layout: data.layout,
                variables: data.variables,
                revision: data.revision,
            }));
            form.put(`/sites/${siteID}/page-types/${type.id}`, { preserveScroll: true });

            return;
        }

        form.transform((data) => ({
            name: data.versionName,
            comment: data.comment,
            layout: data.layout,
            variables: data.variables,
            revision: data.revision,
        }));
        form.put(`/sites/${siteID}/page-types/${type.id}/versions/${version.id}`, { preserveScroll: true });
    }

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        save();
    }

    return (
        <div className="flex w-full flex-col gap-6">
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="min-w-0 space-y-1">
                    <h1 className="truncate text-2xl font-semibold tracking-tight">{form.data.name || type.name}</h1>
                    <div className="flex flex-wrap items-center gap-2 text-sm text-muted">
                        <span>
                            Editing{' '}
                            <span className="text-foreground">{form.data.versionName || 'Untitled version'}</span>
                        </span>
                        {active ? (
                            <span className="rounded-full bg-success-soft px-2 py-0.5 text-xs font-medium text-success-soft-foreground">
                                Active
                            </span>
                        ) : null}
                        <span>· Created {dateFormat.format(new Date(version.created_at))}</span>
                        <span>· Updated {dateFormat.format(new Date(version.updated_at))}</span>
                    </div>
                </div>
                {canManage ? (
                    <div className="flex flex-wrap items-center gap-2">
                        <DeleteTypeButton siteID={siteID} type={type} />
                        <Button isDisabled={form.processing || !form.isDirty} onPress={save}>
                            <Save aria-hidden className="size-4" />
                            {form.processing ? 'Saving…' : 'Save'}
                        </Button>
                    </div>
                ) : null}
            </div>

            {canManage ? null : <p className="text-sm text-muted">Only an administrator can edit page types.</p>}

            <Tabs defaultSelectedKey="general">
                <Tabs.ListContainer className="self-start">
                    <Tabs.List aria-label="Page type editor">
                        <Tabs.Tab id="general">
                            General
                            <Tabs.Indicator />
                        </Tabs.Tab>
                        <Tabs.Tab id="versions">
                            Versions
                            <Tabs.Indicator />
                        </Tabs.Tab>
                    </Tabs.List>
                </Tabs.ListContainer>

                <Tabs.Panel className="pt-4" id="general">
                    <div className="flex flex-col gap-6">
                        {active ? (
                            <Card className="border border-warning/40 bg-warning/5">
                                <Card.Header>
                                    <Card.Title>This version is active</Card.Title>
                                    <Card.Description>
                                        Saving changes updates every page that follows the active version immediately.
                                        Fork a new version first to prepare a change without touching those pages.
                                    </Card.Description>
                                </Card.Header>
                            </Card>
                        ) : null}

                        <TypeForm
                            canManage={canManage}
                            canRename={active}
                            form={form}
                            layouts={layouts}
                            onSubmit={submit}
                            updatedAt={version.updated_at}
                        />
                    </div>
                </Tabs.Panel>

                <Tabs.Panel className="pt-4" id="versions">
                    <div className="flex flex-col gap-6">
                        <TypeVersionNotes
                            canManage={canManage}
                            form={form}
                            onSubmit={submit}
                            versionNameErrorKey={active ? 'version_name' : 'name'}
                        />
                        <TypeVersionList
                            activeVersionID={type.active_version_id}
                            canManage={canManage}
                            selectedVersionID={version.id}
                            siteID={siteID}
                            typeID={type.id}
                            versions={versions}
                        />
                    </div>
                </Tabs.Panel>
            </Tabs>
        </div>
    );
}
