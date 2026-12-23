import { Form } from '@inertiajs/react';
import { Button, Input, Label, Modal, TextField, useOverlayState } from '@heroui/react';
import { Trash2, TriangleAlert } from 'lucide-react';
import { useState } from 'react';

import type { Setting } from '@/shared/types';

/** Deletes a setting after its key is typed; there is no undo. */
export default function DeleteSettingButton({ setting }: { setting: Setting }) {
    const state = useOverlayState();
    const [typed, setTyped] = useState('');

    const matches = typed === setting.key;

    function open() {
        setTyped('');
        state.open();
    }

    return (
        <>
            <Button
                isIconOnly
                aria-label={`Delete ${setting.key}`}
                className="text-danger"
                size="sm"
                variant="ghost"
                onPress={open}
            >
                <Trash2 aria-hidden className="size-4" />
            </Button>

            <Modal.Backdrop isOpen={state.isOpen} onOpenChange={(open) => state.setOpen(open)}>
                <Modal.Container>
                    <Modal.Dialog className="sm:max-w-md">
                        <Modal.CloseTrigger />
                        <Modal.Header>
                            <Modal.Icon className="bg-danger/10 text-danger">
                                <TriangleAlert className="size-5" />
                            </Modal.Icon>
                            <Modal.Heading>Delete {setting.key}?</Modal.Heading>
                            <p className="mt-1.5 text-sm text-muted">
                                The setting is removed forever. This cannot be undone.
                            </p>
                        </Modal.Header>
                        <Modal.Body>
                            <Form
                                action={`/settings/${setting.id}`}
                                className="flex flex-col gap-4"
                                method="delete"
                                onSuccess={() => state.close()}
                            >
                                {({ processing }) => (
                                    <>
                                        <TextField isRequired value={typed} variant="secondary" onChange={setTyped}>
                                            <Label>Type {setting.key} to confirm</Label>
                                            <Input autoFocus placeholder={setting.key} />
                                        </TextField>
                                        <div className="flex justify-end gap-2">
                                            <Button slot="close" type="button" variant="secondary">
                                                Cancel
                                            </Button>
                                            <Button isDisabled={!matches || processing} type="submit" variant="danger">
                                                {processing ? 'Deleting…' : 'Delete setting'}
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
