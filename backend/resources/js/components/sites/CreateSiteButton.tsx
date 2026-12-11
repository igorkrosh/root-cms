import { Form } from '@inertiajs/react';
import { Button, Input, Label, Modal, TextField, useOverlayState } from '@heroui/react';
import { Plus } from 'lucide-react';

import FormError from '@/components/FormError';

/** The "New site" action and its modal form. */
export default function CreateSiteButton() {
    const state = useOverlayState();

    return (
        <>
            <Button onPress={() => state.open()}>
                <Plus aria-hidden className="size-4" />
                New site
            </Button>

            <Modal.Backdrop isOpen={state.isOpen} onOpenChange={(open) => state.setOpen(open)}>
                <Modal.Container>
                    <Modal.Dialog className="sm:max-w-md">
                        <Modal.CloseTrigger />
                        <Modal.Header>
                            <Modal.Heading>New site</Modal.Heading>
                            <p className="mt-1.5 text-sm text-muted">
                                The site opens on its primary domain. More domains can be added later.
                            </p>
                        </Modal.Header>
                        <Modal.Body>
                            <Form
                                action="/sites"
                                className="flex flex-col gap-4"
                                method="post"
                                resetOnSuccess
                                onSuccess={() => state.close()}
                            >
                                {({ errors, processing }) => (
                                    <>
                                        <TextField isRequired name="name" variant="secondary">
                                            <Label>Name</Label>
                                            <Input autoFocus placeholder="Site A" />
                                            <FormError>{errors.name}</FormError>
                                        </TextField>
                                        <TextField isRequired name="host" variant="secondary">
                                            <Label>Primary domain</Label>
                                            <Input placeholder="site-a.localhost" />
                                            <FormError>{errors.host}</FormError>
                                        </TextField>
                                        <div className="flex justify-end gap-2">
                                            <Button slot="close" type="button" variant="secondary">
                                                Cancel
                                            </Button>
                                            <Button isDisabled={processing} type="submit">
                                                {processing ? 'Creating…' : 'Create site'}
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
