import { Form, router } from '@inertiajs/react';
import { Button, Modal, Table, Tooltip, useOverlayState } from '@heroui/react';
import { Pencil, Trash2, TriangleAlert, Upload, Zap } from 'lucide-react';
import { useState, type ReactNode } from 'react';

import CreateTypeVersionButton from '@/components/page-types/CreateTypeVersionButton';
import type { List, PageTypeVersion } from '@/shared/types';

const dateFormat = new Intl.DateTimeFormat(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
});

function formatDate(value: string): string {
    return dateFormat.format(new Date(value));
}

/** Versions of a page type: open, fork, roll out, force on every page and delete. */
export default function TypeVersionList({
    siteID,
    typeID,
    activeVersionID,
    selectedVersionID,
    versions,
    canManage,
}: {
    siteID: string;
    typeID: string;
    activeVersionID: string;
    selectedVersionID: string | null;
    versions: List<PageTypeVersion>;
    canManage: boolean;
}) {
    const [target, setTarget] = useState<PageTypeVersion | null>(null);
    const [force, setForce] = useState(false);
    const state = useOverlayState();
    const selected = versions.items.find((version) => version.id === selectedVersionID);

    function ask(version: PageTypeVersion, forced: boolean) {
        setTarget(version);
        setForce(forced);
        state.open();
    }

    return (
        <div className="flex flex-col gap-3">
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="space-y-1">
                    <h2 className="text-lg font-semibold tracking-tight">Versions</h2>
                    <p className="text-sm text-muted">
                        Editing the active version changes every page that follows it. Fork a new version to prepare a
                        change, then roll it out to all pages or pin it on a single page.
                    </p>
                </div>
                {canManage ? <CreateTypeVersionButton fromVersion={selected} siteID={siteID} typeID={typeID} /> : null}
            </div>

            <Table>
                <Table.ScrollContainer>
                    <Table.Content aria-label="Type versions" className="min-w-[760px]">
                        <Table.Header>
                            <Table.Column isRowHeader>Version</Table.Column>
                            <Table.Column className="w-[160px]">Layout</Table.Column>
                            <Table.Column className="w-[140px]">Status</Table.Column>
                            <Table.Column className="w-[170px]">Updated</Table.Column>
                            <Table.Column className="w-[220px]">
                                <span className="sr-only">Actions</span>
                            </Table.Column>
                        </Table.Header>
                        <Table.Body>
                            {versions.items.map((version) => {
                                const active = version.id === activeVersionID;
                                const selected = version.id === selectedVersionID;

                                return (
                                    <Table.Row key={version.id}>
                                        <Table.Cell>
                                            <div className="truncate font-medium text-foreground">
                                                {version.name || 'Untitled version'}
                                            </div>
                                            <div className="truncate text-xs text-muted">
                                                {version.comment || 'No comment'}
                                            </div>
                                        </Table.Cell>
                                        <Table.Cell className="w-[160px]">
                                            <code className="text-sm text-muted">{version.layout}</code>
                                            <div className="text-xs text-muted">
                                                {version.variables.length === 0
                                                    ? 'No fields'
                                                    : `${version.variables.length} field${
                                                          version.variables.length === 1 ? '' : 's'
                                                      }`}
                                            </div>
                                        </Table.Cell>
                                        <Table.Cell className="w-[140px]">
                                            {active ? (
                                                <span className="rounded-full bg-success-soft px-2 py-0.5 text-xs font-medium text-success-soft-foreground">
                                                    Active
                                                </span>
                                            ) : (
                                                <span className="text-xs text-muted">—</span>
                                            )}
                                        </Table.Cell>
                                        <Table.Cell className="w-[170px]">
                                            <span className="whitespace-nowrap text-sm text-muted">
                                                {formatDate(version.updated_at)}
                                            </span>
                                        </Table.Cell>
                                        <Table.Cell className="w-[220px]">
                                            <div className="flex items-center justify-end gap-1">
                                                {!selected ? (
                                                    <VersionAction
                                                        label="Edit this version"
                                                        onPress={() =>
                                                            router.visit(
                                                                `/sites/${siteID}/page-types/${typeID}?version=${version.id}`,
                                                            )
                                                        }
                                                    >
                                                        <Pencil aria-hidden className="size-4" />
                                                    </VersionAction>
                                                ) : null}
                                                {canManage && !active ? (
                                                    <Form
                                                        action={`/sites/${siteID}/page-types/${typeID}/versions/${version.id}/publish`}
                                                        method="post"
                                                    >
                                                        {({ processing }) => (
                                                            <VersionAction
                                                                isDisabled={processing}
                                                                label="Roll out to all pages"
                                                                submit
                                                            >
                                                                <Upload aria-hidden className="size-4" />
                                                            </VersionAction>
                                                        )}
                                                    </Form>
                                                ) : null}
                                                {canManage && !active ? (
                                                    <VersionAction
                                                        danger
                                                        label="Force on every page"
                                                        onPress={() => ask(version, true)}
                                                    >
                                                        <Zap aria-hidden className="size-4" />
                                                    </VersionAction>
                                                ) : null}
                                                {canManage && !active ? (
                                                    <VersionAction
                                                        danger
                                                        label="Delete version"
                                                        onPress={() => ask(version, false)}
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

            <Modal.Backdrop isOpen={state.isOpen} onOpenChange={(open) => state.setOpen(open)}>
                <Modal.Container>
                    <Modal.Dialog className="sm:max-w-md">
                        <Modal.CloseTrigger />
                        <Modal.Header>
                            {force ? (
                                <Modal.Icon className="bg-danger/10 text-danger">
                                    <TriangleAlert className="size-5" />
                                </Modal.Icon>
                            ) : null}
                            <Modal.Heading>
                                {force ? 'Force this version on every page?' : 'Delete this version?'}
                            </Modal.Heading>
                            <p className="mt-1.5 text-sm text-muted">
                                {force
                                    ? 'Every page of this type switches to the chosen version, including pages that pinned another version. Their pins are cleared.'
                                    : 'The version and its fields are removed permanently. The active version and versions a page pins cannot be deleted.'}
                            </p>
                        </Modal.Header>
                        <Modal.Body>
                            {target ? (
                                <Form
                                    action={
                                        force
                                            ? `/sites/${siteID}/page-types/${typeID}/versions/${target.id}/publish`
                                            : `/sites/${siteID}/page-types/${typeID}/versions/${target.id}`
                                    }
                                    className="flex flex-col gap-3"
                                    method={force ? 'post' : 'delete'}
                                    onSuccess={() => state.close()}
                                >
                                    {({ errors, processing }) => (
                                        <>
                                            {force ? <input name="force" type="hidden" value="1" /> : null}
                                            {'version' in errors ? (
                                                <p className="text-sm text-danger">{errors.version}</p>
                                            ) : null}
                                            <div className="flex justify-end gap-2">
                                                <Button slot="close" type="button" variant="secondary">
                                                    Cancel
                                                </Button>
                                                <Button
                                                    isDisabled={processing}
                                                    type="submit"
                                                    variant={force ? 'danger' : 'primary'}
                                                >
                                                    {processing
                                                        ? 'Saving…'
                                                        : force
                                                          ? 'Force on every page'
                                                          : 'Delete version'}
                                                </Button>
                                            </div>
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

/** One icon action in the versions table: a ghost button with a tooltip. */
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
