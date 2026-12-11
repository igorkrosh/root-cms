import { useForm } from '@inertiajs/react';
import { Button, Input, Label, Modal, TextField, useOverlayState } from '@heroui/react';
import { Plus } from 'lucide-react';
import type { FormEvent } from 'react';

import FormError from '@/components/FormError';
import type { List, PageTypeLayout } from '@/shared/types';

/** Creates a page type by name; its layout and text fields are edited on its page. */
export default function TypeFormButton({ siteID, layouts }: { siteID: string; layouts: List<PageTypeLayout> }) {
    const state = useOverlayState();
    const defaultLayout = layouts.items[0]?.name ?? 'base';
    const form = useForm({ name: '', layout: defaultLayout });

    function open() {
        form.setData({ name: '', layout: defaultLayout });
        form.clearErrors();
        state.open();
    }

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        form.post(`/sites/${siteID}/page-types`, { preserveScroll: true, onSuccess: () => state.close() });
    }

    return (
        <>
            <Button onPress={open}>
                <Plus aria-hidden className="size-4" />
                New type
            </Button>

            <Modal.Backdrop isOpen={state.isOpen} onOpenChange={(open) => state.setOpen(open)}>
                <Modal.Container>
                    <Modal.Dialog className="sm:max-w-md">
                        <Modal.CloseTrigger />
                        <Modal.Header>
                            <Modal.Heading>New page type</Modal.Heading>
                            <p className="mt-1.5 text-sm text-muted">
                                Give it a name. You choose its layout and text fields on the next screen.
                            </p>
                        </Modal.Header>
                        <Modal.Body>
                            <form className="flex flex-col gap-4" onSubmit={submit}>
                                <TextField
                                    isRequired
                                    value={form.data.name}
                                    variant="secondary"
                                    onChange={(name) => form.setData('name', name)}
                                >
                                    <Label>Name</Label>
                                    <Input autoFocus placeholder="News" />
                                    <FormError>{form.errors.name}</FormError>
                                </TextField>

                                <div className="flex justify-end gap-2">
                                    <Button slot="close" type="button" variant="secondary">
                                        Cancel
                                    </Button>
                                    <Button isDisabled={form.processing} type="submit">
                                        {form.processing ? 'Creating…' : 'Create'}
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
