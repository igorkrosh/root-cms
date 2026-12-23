import { Form, router } from '@inertiajs/react';
import { Button, Modal, Table, Tooltip, useOverlayState } from '@heroui/react';
import { GitBranch, History, Pencil, Trash2, Upload } from 'lucide-react';
import { useState, type ReactNode } from 'react';

import type { List, Page, Version } from '@/shared/types';
import { initial } from '@/shared/ui/initial';
import CreateVersionButton from './CreateVersionButton';
import PreviewVersionButton from './PreviewVersionButton';

const dateFormat = new Intl.DateTimeFormat(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
});

function formatDate(value: string): string {
    return dateFormat.format(new Date(value));
}

/** Versions of a page: edit, preview, fork, publish and delete. */
export default function VersionList({
    siteID,
    pageID,
    pageStatus,
    publishedVersionID,
    activeVersionID,
    versions,
    canWrite,
    canPublish,
}: {
    siteID: string;
    pageID: string;
    pageStatus: Page['status'];
    publishedVersionID: string | null;
    activeVersionID: string;
    versions: List<Version>;
    canWrite: boolean;
    canPublish: boolean;
}) {
    const deleteState = useOverlayState();
    const [deleteTarget, setDeleteTarget] = useState<Version | null>(null);

    function askDelete(version: Version) {
        setDeleteTarget(version);
        deleteState.open();
    }

    return (
        <div className="flex flex-col gap-3">
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="space-y-1">
                    <h2 className="flex items-center gap-2 text-lg font-semibold tracking-tight">
                        <History aria-hidden className="size-4" />
                        Versions
                    </h2>
                    <p className="text-sm text-muted">
                        Every version is editable and shared with the site team. The page rolls out one of them; forking
                        copies content into a new version.
                    </p>
                </div>
                {canWrite ? <CreateVersionButton pageID={pageID} siteID={siteID} /> : null}
            </div>

            {versions.items.length > 0 ? (
                <Table>
                    <Table.ScrollContainer>
                        <Table.Content aria-label="Versions" className="min-w-[860px]">
                            <Table.Header>
                                <Table.Column className="w-[34%] min-w-[240px]" isRowHeader>
                                    Version
                                </Table.Column>
                                <Table.Column className="w-[180px]">Author</Table.Column>
                                <Table.Column className="w-[170px]">Status</Table.Column>
                                <Table.Column className="w-[160px]">Updated</Table.Column>
                                <Table.Column className="w-[200px]">
                                    <span className="sr-only">Actions</span>
                                </Table.Column>
                            </Table.Header>
                            <Table.Body>
                                {versions.items.map((version) => {
                                    const live = version.id === publishedVersionID;
                                    const active = version.id === activeVersionID;
                                    const source = version.forked_from_version_id
                                        ? versions.items.find((item) => item.id === version.forked_from_version_id)
                                        : undefined;
                                    const sourceLabel = version.forked_from_version_id
                                        ? source
                                            ? `Fork of ${source.name || source.title}`
                                            : 'Forked version'
                                        : '';

                                    return (
                                        <Table.Row key={version.id}>
                                            <Table.Cell>
                                                <div className="flex min-w-0 flex-col">
                                                    <div className="flex min-w-0 items-center gap-1.5">
                                                        <span className="truncate font-medium text-foreground">
                                                            {version.name || 'Untitled version'}
                                                        </span>
                                                        {version.forked_from_version_id ? (
                                                            <Tooltip delay={0}>
                                                                <Tooltip.Trigger
                                                                    aria-label={sourceLabel}
                                                                    className="inline-flex shrink-0 text-muted"
                                                                >
                                                                    <GitBranch aria-hidden className="size-3.5" />
                                                                </Tooltip.Trigger>
                                                                <Tooltip.Content>{sourceLabel}</Tooltip.Content>
                                                            </Tooltip>
                                                        ) : null}
                                                    </div>
                                                    <span className="truncate text-xs text-muted">{version.title}</span>
                                                    {version.comment ? (
                                                        <span
                                                            className="truncate text-xs text-muted"
                                                            title={version.comment}
                                                        >
                                                            {version.comment}
                                                        </span>
                                                    ) : null}
                                                </div>
                                            </Table.Cell>
                                            <Table.Cell>
                                                {version.author ? (
                                                    <div className="flex min-w-0 items-center gap-2">
                                                        <span
                                                            aria-hidden
                                                            className="flex size-7 shrink-0 items-center justify-center rounded-full bg-default text-xs font-semibold text-foreground"
                                                        >
                                                            {initial(version.author.email)}
                                                        </span>
                                                        <div className="min-w-0">
                                                            <div
                                                                className="truncate text-sm text-muted"
                                                                title={version.author.email}
                                                            >
                                                                {version.author.email}
                                                            </div>
                                                            <div className="text-xs text-muted">
                                                                {version.actor_kind}
                                                            </div>
                                                        </div>
                                                    </div>
                                                ) : (
                                                    <span className="text-sm text-muted">—</span>
                                                )}
                                            </Table.Cell>
                                            <Table.Cell>
                                                <div className="flex flex-wrap gap-1">
                                                    {live ? (
                                                        <span className="rounded-full bg-success-soft px-2 py-0.5 text-xs font-medium text-success-soft-foreground">
                                                            {pageStatus === 'hidden' ? 'Last live' : 'Live'}
                                                        </span>
                                                    ) : null}
                                                    {active ? (
                                                        <span className="rounded-full bg-accent-soft px-2 py-0.5 text-xs font-medium text-accent-soft-foreground">
                                                            Editing
                                                        </span>
                                                    ) : null}
                                                    {!live && !active ? (
                                                        <span className="text-xs text-muted">—</span>
                                                    ) : null}
                                                </div>
                                            </Table.Cell>
                                            <Table.Cell>
                                                <span className="whitespace-nowrap text-sm text-muted">
                                                    {formatDate(version.updated_at)}
                                                </span>
                                            </Table.Cell>
                                            <Table.Cell>
                                                <div className="flex items-center justify-end gap-1">
                                                    <PreviewVersionButton
                                                        pageID={pageID}
                                                        siteID={siteID}
                                                        versionID={version.id}
                                                    />
                                                    {!active ? (
                                                        <VersionAction
                                                            label="Edit this version"
                                                            onPress={() =>
                                                                router.visit(
                                                                    `/sites/${siteID}/pages/${pageID}?version=${version.id}`,
                                                                )
                                                            }
                                                        >
                                                            <Pencil aria-hidden className="size-4" />
                                                        </VersionAction>
                                                    ) : null}
                                                    {canWrite ? (
                                                        <CreateVersionButton
                                                            iconOnly
                                                            fromVersion={version}
                                                            pageID={pageID}
                                                            siteID={siteID}
                                                        />
                                                    ) : null}
                                                    {canPublish && !live ? (
                                                        <Form
                                                            action={`/sites/${siteID}/pages/${pageID}/publish`}
                                                            method="post"
                                                        >
                                                            {({ processing }) => (
                                                                <>
                                                                    <input
                                                                        name="version_id"
                                                                        type="hidden"
                                                                        value={version.id}
                                                                    />
                                                                    <VersionAction
                                                                        isDisabled={processing}
                                                                        label="Roll out"
                                                                        submit
                                                                    >
                                                                        <Upload aria-hidden className="size-4" />
                                                                    </VersionAction>
                                                                </>
                                                            )}
                                                        </Form>
                                                    ) : null}
                                                    {canWrite && !live ? (
                                                        <VersionAction
                                                            danger
                                                            label="Delete"
                                                            onPress={() => askDelete(version)}
                                                        >
                                                            <Trash2 aria-hidden className="size-4" />
                                                        </VersionAction>
                                                    ) : null}
                                                </div>
                                            </Table.Cell>
                                        </Table.Row>
                                    );
                                })}
                            </Table.Body>
                        </Table.Content>
                    </Table.ScrollContainer>
                </Table>
            ) : (
                <p className="text-sm text-muted">No versions yet. Create one to start editing.</p>
            )}

            <Modal.Backdrop isOpen={deleteState.isOpen} onOpenChange={(open) => deleteState.setOpen(open)}>
                <Modal.Container>
                    <Modal.Dialog className="sm:max-w-md">
                        <Modal.CloseTrigger />
                        <Modal.Header>
                            <Modal.Heading>Delete this version?</Modal.Heading>
                            <p className="mt-1.5 text-sm text-muted">
                                {deleteTarget?.name
                                    ? `“${deleteTarget.name}” and its content`
                                    : 'The version and its content'}{' '}
                                are removed permanently. The page stays on the live version.
                            </p>
                        </Modal.Header>
                        <Modal.Body>
                            {deleteTarget ? (
                                <Form
                                    action={`/sites/${siteID}/pages/${pageID}/versions/${deleteTarget.id}`}
                                    className="flex justify-end gap-2"
                                    method="delete"
                                    onSuccess={() => deleteState.close()}
                                >
                                    {({ processing }) => (
                                        <>
                                            <Button slot="close" type="button" variant="secondary">
                                                Cancel
                                            </Button>
                                            <Button isDisabled={processing} type="submit" variant="danger">
                                                {processing ? 'Deleting…' : 'Delete version'}
                                            </Button>
                                        </>
                                    )}
                                </Form>
                            ) : null}
                        </Modal.Body>
                    </Modal.Dialog>
                </Modal.Container>
            </Modal.Backdrop>
        </div>
    );
}

/**
 * One icon action in the versions table: a ghost button with a tooltip. A
 * publish form passes `submit`; everything else runs `onPress`.
 */
function VersionAction({
    label,
    danger = false,
    isDisabled = false,
    submit = false,
    onPress,
    children,
}: {
    label: string;
    danger?: boolean;
    isDisabled?: boolean;
    submit?: boolean;
    onPress?: () => void;
    children: ReactNode;
}) {
    return (
        <Tooltip delay={0}>
            <Button
                isIconOnly
                aria-label={label}
                className={danger ? 'text-danger' : 'text-muted'}
                isDisabled={isDisabled}
                size="sm"
                type={submit ? 'submit' : 'button'}
                variant="ghost"
                onPress={submit ? undefined : onPress}
            >
                {children}
            </Button>
            <Tooltip.Content>{label}</Tooltip.Content>
        </Tooltip>
    );
}
