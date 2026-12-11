import { Form } from '@inertiajs/react';
import { Button, Input, Label, Modal, TextArea, TextField, useOverlayState } from '@heroui/react';
import { GitBranch, GitCommitHorizontal } from 'lucide-react';

import FormError from '@/components/FormError';
import type { Version } from '@/shared/types';

/**
 * Creates a blank version, or forks the given one. A fork copies the content
 * and leaves the source untouched.
 */
export default function CreateVersionButton({
    siteID,
    pageID,
    fromVersion,
    isDisabled = false,
    iconOnly = false,
}: {
    siteID: string;
    pageID: string;
    fromVersion?: Version;
    isDisabled?: boolean;
    iconOnly?: boolean;
}) {
    const state = useOverlayState();
    const fork = fromVersion !== undefined;
    const label = fork ? 'Fork version' : 'New version';

    return (
        <>
            {iconOnly ? (
                <Button isIconOnly aria-label={label} size="sm" variant="ghost" onPress={() => state.open()}>
                    <GitBranch aria-hidden className="size-4" />
                </Button>
            ) : (
                <Button isDisabled={isDisabled} variant="secondary" onPress={() => state.open()}>
                    {fork ? (
                        <GitBranch aria-hidden className="size-4" />
                    ) : (
                        <GitCommitHorizontal aria-hidden className="size-4" />
                    )}
                    {label}
                </Button>
            )}

            <Modal.Backdrop isOpen={state.isOpen} onOpenChange={(open) => state.setOpen(open)}>
                <Modal.Container>
                    <Modal.Dialog className="sm:max-w-md">
                        <Modal.CloseTrigger />
                        <Modal.Header>
                            <Modal.Heading>{fork ? 'Fork this version' : 'New version'}</Modal.Heading>
                            <p className="mt-1.5 text-sm text-muted">
                                {fork
                                    ? 'Copies the content into a new version. The source stays as it is.'
                                    : 'Starts an empty version. Nothing changes on the public page until you publish it.'}
                            </p>
                        </Modal.Header>
                        <Modal.Body>
                            <Form
                                action={`/sites/${siteID}/pages/${pageID}/versions`}
                                className="flex flex-col gap-4"
                                method="post"
                                onSuccess={() => state.close()}
                            >
                                {({ errors, processing }) => (
                                    <>
                                        {fork ? (
                                            <input name="from_version_id" type="hidden" value={fromVersion.id} />
                                        ) : (
                                            <TextField isRequired name="title" variant="secondary">
                                                <Label>Title</Label>
                                                <Input autoFocus placeholder="About us" />
                                                <FormError>{errors.title}</FormError>
                                            </TextField>
                                        )}
                                        <TextField
                                            defaultValue={
                                                fork ? `Fork of ${fromVersion.name || fromVersion.title}` : ''
                                            }
                                            isRequired={!fork}
                                            name="name"
                                            variant="secondary"
                                        >
                                            <Label>Version name</Label>
                                            <Input
                                                autoFocus={fork}
                                                placeholder={
                                                    fork
                                                        ? `Fork of ${fromVersion.name || fromVersion.title}`
                                                        : 'Before the redesign'
                                                }
                                            />
                                            <FormError>{errors.name}</FormError>
                                        </TextField>
                                        <TextField name="comment" variant="secondary">
                                            <Label>Comment</Label>
                                            <TextArea rows={2} placeholder="What changed and why" />
                                            <FormError>{errors.comment}</FormError>
                                        </TextField>
                                        <div className="flex justify-end gap-2">
                                            <Button slot="close" type="button" variant="secondary">
                                                Cancel
                                            </Button>
                                            <Button isDisabled={processing} type="submit">
                                                {processing ? 'Creating…' : fork ? 'Fork version' : 'Create version'}
                                            </Button>
                                        </div>
                                    </>
                                )}
                            </Form>
                        </Modal.Body>
                    </Modal.Dialog>
                </Modal.Container>
            </Modal.Backdrop>
        </>
    );
}
