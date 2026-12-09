import { Form } from '@inertiajs/react';
import { Button, Input, Label, Modal, TextField, useOverlayState } from '@heroui/react';
import { Trash2, TriangleAlert } from 'lucide-react';
import { useState } from 'react';

import type { Page } from '@/shared/types';

/** Deletes a page after its path is typed; there is no undo. */
export default function DeletePageButton({
    siteID,
    page,
    iconOnly = false,
}: {
    siteID: string;
    page: Page;
    iconOnly?: boolean;
}) {
    const state = useOverlayState();
    const [typed, setTyped] = useState('');

    const matches = typed === page.path;

    function open() {
        setTyped('');
        state.open();
    }

    return (
        <>
            {iconOnly ? (
                <Button
                    isIconOnly
                    aria-label={`Delete ${page.path}`}
                    className="text-danger"
                    size="sm"
                    variant="ghost"
                    onPress={open}
                >
                    <Trash2 aria-hidden className="size-4" />
                </Button>
            ) : (
                <Button variant="danger" onPress={open}>
                    Delete page
                </Button>
            )}

            <Modal.Backdrop isOpen={state.isOpen} onOpenChange={(open) => state.setOpen(open)}>
                <Modal.Container>
                    <Modal.Dialog className="sm:max-w-md">
                        <Modal.CloseTrigger />
                        <Modal.Header>
                            <Modal.Icon className="bg-danger/10 text-danger">
                                <TriangleAlert className="size-5" />
                            </Modal.Icon>
                            <Modal.Heading>Delete {page.path}?</Modal.Heading>
                            <p className="mt-1.5 text-sm text-muted">
                                The page and all its versions are removed forever. The public URL stops resolving.
                            </p>
                        </Modal.Header>
                        <Modal.Body>
                            <Form
                                action={`/sites/${siteID}/pages/${page.id}`}
                                className="flex flex-col gap-4"
                                method="delete"
                                onSuccess={() => state.close()}
                            >
                                {({ processing }) => (
                                    <>
                                        <TextField isRequired value={typed} variant="secondary" onChange={setTyped}>
                                            <Label>Type {page.path} to confirm</Label>
                                            <Input autoFocus placeholder={page.path} />
                                        </TextField>
                                        <div className="flex justify-end gap-2">
                                            <Button slot="close" type="button" variant="secondary">
                                                Cancel
                                            </Button>
                                            <Button isDisabled={!matches || processing} type="submit" variant="danger">
                                                {processing ? 'Deleting…' : 'Delete page'}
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
