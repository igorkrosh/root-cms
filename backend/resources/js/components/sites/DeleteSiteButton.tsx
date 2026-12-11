import { Form } from '@inertiajs/react';
import { Button, Input, Label, Modal, TextField, useOverlayState } from '@heroui/react';
import { TriangleAlert } from 'lucide-react';
import { useState } from 'react';

import type { Site } from '@/shared/types';

/** Deletes a site after the name is typed; there is no undo. */
export default function DeleteSiteButton({ site }: { site: Site }) {
    const state = useOverlayState();
    const [typed, setTyped] = useState('');

    const matches = typed === site.name;

    function open() {
        setTyped('');
        state.open();
    }

    return (
        <>
            <Button variant="danger" onPress={open}>
                Delete site
            </Button>

            <Modal.Backdrop isOpen={state.isOpen} onOpenChange={(open) => state.setOpen(open)}>
                <Modal.Container>
                    <Modal.Dialog className="sm:max-w-md">
                        <Modal.CloseTrigger />
                        <Modal.Header>
                            <Modal.Icon className="bg-danger/10 text-danger">
                                <TriangleAlert className="size-5" />
                            </Modal.Icon>
                            <Modal.Heading>Delete {site.name}?</Modal.Heading>
                            <p className="mt-1.5 text-sm text-muted">
                                The site, its domains and its content are removed forever. This cannot be undone.
                            </p>
                        </Modal.Header>
                        <Modal.Body>
                            <Form
                                action={`/sites/${site.id}`}
                                className="flex flex-col gap-4"
                                method="delete"
                                onSuccess={() => state.close()}
                            >
                                {({ processing }) => (
                                    <>
                                        <TextField isRequired value={typed} variant="secondary" onChange={setTyped}>
                                            <Label>Type {site.name} to confirm</Label>
                                            <Input autoFocus placeholder={site.name} />
                                        </TextField>
                                        <div className="flex justify-end gap-2">
                                            <Button slot="close" type="button" variant="secondary">
                                                Cancel
                                            </Button>
                                            <Button isDisabled={!matches || processing} type="submit" variant="danger">
                                                {processing ? 'Deleting…' : 'Delete site'}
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
