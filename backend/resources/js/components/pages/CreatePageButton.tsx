import { Form } from '@inertiajs/react';
import { Button, Input, Label, Modal, TextField, useOverlayState } from '@heroui/react';
import { Plus } from 'lucide-react';

import FormError from '@/components/FormError';

/** Creates a draft page with its first version and opens it. */
export default function CreatePageButton({ siteID }: { siteID: string }) {
    const state = useOverlayState();

    return (
        <>
            <Button onPress={() => state.open()}>
                <Plus aria-hidden className="size-4" />
                New page
            </Button>

            <Modal.Backdrop isOpen={state.isOpen} onOpenChange={(open) => state.setOpen(open)}>
                <Modal.Container>
                    <Modal.Dialog className="sm:max-w-md">
                        <Modal.CloseTrigger />
                        <Modal.Header>
                            <Modal.Heading>New page</Modal.Heading>
                            <p className="mt-1.5 text-sm text-muted">
                                The page starts as a draft. Nothing is public until you roll out a version.
                            </p>
                        </Modal.Header>
                        <Modal.Body>
                            <Form
                                action={`/sites/${siteID}/pages`}
                                className="flex flex-col gap-4"
                                method="post"
                                onSuccess={() => state.close()}
                            >
                                {({ errors, processing }) => (
                                    <>
                                        <TextField defaultValue="/" isRequired name="path" variant="secondary">
                                            <Label>Path</Label>
                                            <Input autoFocus placeholder="/about" />
                                            <FormError>{errors.path}</FormError>
                                        </TextField>
                                        <TextField isRequired name="title" variant="secondary">
                                            <Label>Title</Label>
                                            <Input placeholder="About us" />
                                            <FormError>{errors.title}</FormError>
                                        </TextField>
                                        <div className="flex justify-end gap-2">
                                            <Button slot="close" type="button" variant="secondary">
                                                Cancel
                                            </Button>
                                            <Button isDisabled={processing} type="submit">
                                                {processing ? 'Creating…' : 'Create page'}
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
