import { useForm } from '@inertiajs/react';
import { Button, Input, Label, Modal, TextArea, TextField, useOverlayState } from '@heroui/react';
import { GitBranch } from 'lucide-react';
import type { FormEvent } from 'react';

import FormError from '@/components/FormError';
import type { PageTypeVersion } from '@/shared/types';

/**
 * Creates a version of a page type, optionally copying the selected one. Both
 * notes are optional; a fork prefills a name from the source.
 */
export default function CreateTypeVersionButton({
    siteID,
    typeID,
    fromVersion,
}: {
    siteID: string;
    typeID: string;
    fromVersion?: PageTypeVersion;
}) {
    const state = useOverlayState();
    const form = useForm({
        name: fromVersion ? `Fork of ${fromVersion.name || 'a version'}` : '',
        comment: '',
    });

    function open() {
        form.setData({
            name: fromVersion ? `Fork of ${fromVersion.name || 'a version'}` : '',
            comment: '',
        });
        form.clearErrors();
        state.open();
    }

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        form.post(`/sites/${siteID}/page-types/${typeID}/versions`, {
            preserveScroll: true,
            onSuccess: () => state.close(),
        });
    }

    return (
        <>
            <Button variant="secondary" onPress={open}>
                <GitBranch aria-hidden className="size-4" />
                New version
            </Button>

            <Modal.Backdrop isOpen={state.isOpen} onOpenChange={(open) => state.setOpen(open)}>
                <Modal.Container>
                    <Modal.Dialog className="sm:max-w-md">
                        <Modal.CloseTrigger />
                        <Modal.Header>
                            <Modal.Heading>New version</Modal.Heading>
                            <p className="mt-1.5 text-sm text-muted">
                                {fromVersion
                                    ? 'Copies the layout and fields of the selected version. The source stays as it is.'
                                    : 'Starts a new structure for this type.'}
                            </p>
                        </Modal.Header>
                        <Modal.Body>
                            <form className="flex flex-col gap-4" onSubmit={submit}>
                                {fromVersion ? (
                                    <input name="from_version_id" type="hidden" value={fromVersion.id} />
                                ) : null}

                                <TextField
                                    value={form.data.name}
                                    variant="secondary"
                                    onChange={(name) => form.setData('name', name)}
                                >
                                    <Label>Version name</Label>
                                    <Input autoFocus placeholder="Before the redesign" />
                                    <FormError>{form.errors.name}</FormError>
                                </TextField>

                                <TextField
                                    value={form.data.comment}
                                    variant="secondary"
                                    onChange={(comment) => form.setData('comment', comment)}
                                >
                                    <Label>Comment</Label>
                                    <TextArea rows={3} placeholder="What changed and why" />
                                    <FormError>{form.errors.comment}</FormError>
                                </TextField>

                                <div className="flex justify-end gap-2">
                                    <Button slot="close" type="button" variant="secondary">
                                        Cancel
                                    </Button>
                                    <Button isDisabled={form.processing} type="submit">
                                        {form.processing ? 'Creating…' : 'Create version'}
                                    </Button>
                                </div>
                            </form>
                        </Modal.Body>
                    </Modal.Dialog>
                </Modal.Container>
            </Modal.Backdrop>
        </>
    );
}
