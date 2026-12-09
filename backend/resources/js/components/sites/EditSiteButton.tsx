import { Form } from '@inertiajs/react';
import { Button, Input, Label, Modal, TextField, useOverlayState } from '@heroui/react';
import { Pencil } from 'lucide-react';

import FormError from '@/components/FormError';
import type { Site } from '@/shared/types';

/** Renames a site through a modal form. */
export default function EditSiteButton({ site }: { site: Site }) {
    const state = useOverlayState();

    return (
        <>
            <Button variant="secondary" onPress={() => state.open()}>
                <Pencil aria-hidden className="size-4" />
                Edit
            </Button>

            <Modal.Backdrop isOpen={state.isOpen} onOpenChange={(open) => state.setOpen(open)}>
                <Modal.Container>
                    <Modal.Dialog className="sm:max-w-md">
                        <Modal.CloseTrigger />
                        <Modal.Header>
                            <Modal.Heading>Edit site</Modal.Heading>
                        </Modal.Header>
                        <Modal.Body>
                            <Form
                                action={`/sites/${site.id}`}
                                className="flex flex-col gap-4"
                                method="patch"
                                onSuccess={() => state.close()}
                            >
                                {({ errors, processing }) => (
                                    <>
                                        <TextField isRequired defaultValue={site.name} name="name" variant="secondary">
                                            <Label>Name</Label>
                                            <Input autoFocus placeholder="Site A" />
                                            <FormError>{errors.name}</FormError>
                                        </TextField>
                                        <div className="flex justify-end gap-2">
                                            <Button slot="close" type="button" variant="secondary">
                                                Cancel
                                            </Button>
                                            <Button isDisabled={processing} type="submit">
                                                {processing ? 'Saving…' : 'Save'}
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
